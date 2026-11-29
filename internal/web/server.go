// Package web serve a landing page, as páginas internas e os arquivos estáticos.
package web

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/danielvm-git/starter-go/internal/store"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static
var staticFS embed.FS

// PageStore é o que a camada web precisa do banco.
type PageStore interface {
	Page(ctx context.Context, slug string) (store.Page, error)
	Ping(ctx context.Context) error
}

// Options configura textos e logs do site.
type Options struct {
	AppName string
	RepoURL string
	Version string
	Logger  *slog.Logger
}

type server struct {
	st  PageStore
	opt Options
	tpl *template.Template
}

// New monta o roteador HTTP com todas as rotas do app.
func New(st PageStore, opt Options) (http.Handler, error) {
	if opt.Logger == nil {
		opt.Logger = slog.Default()
	}
	tpl, err := template.New("").Funcs(template.FuncMap{
		"paragraphs": paragraphs,
		"initial":    initial,
	}).ParseFS(templatesFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}

	s := &server{st: st, opt: opt, tpl: tpl}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.landing)
	mux.HandleFunc("GET /app", s.appIndex)
	mux.HandleFunc("GET /app/{$}", s.appIndex)
	mux.HandleFunc("GET /app/{slug}", s.page)
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /version", s.version)
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheFor(24*time.Hour, http.FileServerFS(static))))
	return s.middleware(mux), nil
}

// ---- dados das telas ----

type navItem struct {
	Href   string
	Label  string
	Icon   string
	Active bool
}

type navSection struct {
	Label string
	Items []navItem
}

type viewData struct {
	AppName  string
	RepoURL  string
	Version  string
	Year     int
	Nav      []navSection
	Section  string
	Page     store.Page
	NotFound bool
}

func (s *server) base() viewData {
	return viewData{
		AppName: s.opt.AppName,
		RepoURL: s.opt.RepoURL,
		Version: s.opt.Version,
		Year:    time.Now().Year(),
	}
}

func buildNav(activeSlug string) (nav []navSection, section string) {
	for _, sec := range Menu {
		ns := navSection{Label: sec.Label}
		for _, it := range sec.Items {
			active := it.Slug == activeSlug
			if active {
				section = sec.Label
			}
			ns.Items = append(ns.Items, navItem{
				Href:   "/app/" + it.Slug,
				Label:  it.Label,
				Icon:   it.Icon,
				Active: active,
			})
		}
		nav = append(nav, ns)
	}
	return nav, section
}

// ---- handlers ----

func (s *server) landing(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "landing", s.base())
}

func (s *server) appIndex(w http.ResponseWriter, r *http.Request) {
	target := "/"
	if len(Menu) > 0 && len(Menu[0].Items) > 0 {
		target = "/app/" + Menu[0].Items[0].Slug
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (s *server) page(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	data := s.base()
	data.Nav, data.Section = buildNav(slug)

	p, err := s.st.Page(r.Context(), slug)
	status := http.StatusOK
	switch {
	case errors.Is(err, store.ErrNotFound):
		status = http.StatusNotFound
		data.NotFound = true
		p = store.Page{
			Slug:  slug,
			Title: "Página não encontrada",
			Body:  "Não existe página com esse endereço. Escolha uma opção no menu ao lado.",
		}
	case err != nil:
		s.opt.Logger.Error("buscar página", "slug", slug, "err", err)
		http.Error(w, "Erro ao carregar a página.", http.StatusInternalServerError)
		return
	}
	data.Page = p
	s.render(w, status, "app", data)
}

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.st.Ping(ctx); err != nil {
		s.opt.Logger.Warn("healthz: banco indisponível", "err", err)
		http.Error(w, "db unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

func (s *server) version(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"version": s.opt.Version})
}

// ---- render e middlewares ----

func (s *server) render(w http.ResponseWriter, status int, name string, data viewData) {
	var buf bytes.Buffer
	if err := s.tpl.ExecuteTemplate(&buf, name, data); err != nil {
		s.opt.Logger.Error("render", "template", name, "err", err)
		http.Error(w, "Erro ao montar a página.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		h := rec.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		defer func() {
			if v := recover(); v != nil {
				s.opt.Logger.Error("panic", "path", r.URL.Path, "err", v)
				http.Error(rec, "Erro interno.", http.StatusInternalServerError)
			}
			if r.URL.Path != "/healthz" {
				s.opt.Logger.Info("http", "method", r.Method, "path", r.URL.Path,
					"status", rec.status, "ms", time.Since(start).Milliseconds())
			}
		}()
		next.ServeHTTP(rec, r)
	})
}

func cacheFor(d time.Duration, next http.Handler) http.Handler {
	v := "public, max-age=" + strconv.Itoa(int(d.Seconds()))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", v)
		next.ServeHTTP(w, r)
	})
}

// ---- funções dos templates ----

// paragraphs quebra o texto do banco em parágrafos (separados por linha em branco).
func paragraphs(s string) []string {
	var out []string
	for _, p := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// initial devolve a primeira letra do nome do app, para o logo.
func initial(s string) string {
	r, _ := utf8.DecodeRuneInString(strings.TrimSpace(s))
	if r == utf8.RuneError {
		return "?"
	}
	return string(unicode.ToUpper(r))
}

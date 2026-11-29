package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielvm-git/starter-go/internal/store"
)

type fakeStore struct {
	pages   map[string]store.Page
	pingErr error
}

func (f fakeStore) Page(_ context.Context, slug string) (store.Page, error) {
	p, ok := f.pages[slug]
	if !ok {
		return store.Page{}, store.ErrNotFound
	}
	return p, nil
}

func (f fakeStore) Ping(context.Context) error { return f.pingErr }

func newTestServer(t *testing.T, st PageStore) *httptest.Server {
	t.Helper()
	h, err := New(st, Options{
		AppName: "Starter",
		RepoURL: "https://github.com/danielvm-git/starter-go",
		Version: "0.1.0",
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

var seeded = fakeStore{pages: map[string]store.Page{
	"hello": {Slug: "hello", Title: "Hello world", Body: "Olá do banco.\n\nSegundo parágrafo."},
	"sobre": {Slug: "sobre", Title: "Sobre", Body: "Texto sobre."},
}}

func get(t *testing.T, client *http.Client, url string) (int, string, http.Header) {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

func mustContain(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(body, p) {
			t.Errorf("resposta não contém %q", p)
		}
	}
}

func TestLanding(t *testing.T) {
	srv := newTestServer(t, seeded)
	code, body, _ := get(t, srv.Client(), srv.URL+"/")
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	mustContain(t, body, "Seu próximo app começa aqui", "v0.1.0", "Built with BigPowers", `href="/app"`)
}

func TestAppRedirectsToFirstMenuItem(t *testing.T) {
	srv := newTestServer(t, seeded)
	client := srv.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	for _, path := range []string{"/app", "/app/"} {
		code, _, h := get(t, client, srv.URL+path)
		if code != http.StatusFound || h.Get("Location") != "/app/hello" {
			t.Errorf("%s: status %d, Location %q", path, code, h.Get("Location"))
		}
	}
}

func TestPageShowsDBTextAndBothMenuSections(t *testing.T) {
	srv := newTestServer(t, seeded)
	code, body, _ := get(t, srv.Client(), srv.URL+"/app/hello")
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	mustContain(t, body,
		"<title>Hello world · Starter</title>",
		"<p>Olá do banco.</p><p>Segundo parágrafo.</p>",
		`<div class="sb-label">Início</div>`,
		`<div class="sb-label">Informações</div>`,
		`aria-current="page"`,
		"Início / Hello world",
		"v0.1.0",
	)

	_, body, _ = get(t, srv.Client(), srv.URL+"/app/sobre")
	mustContain(t, body, "Informações / Sobre", "Texto sobre.")
}

func TestUnknownPageIs404InsideShell(t *testing.T) {
	srv := newTestServer(t, seeded)
	code, body, _ := get(t, srv.Client(), srv.URL+"/app/nao-existe")
	if code != http.StatusNotFound {
		t.Fatalf("status = %d", code)
	}
	mustContain(t, body, "Página não encontrada", `class="sb-nav"`)
}

func TestHealthzAndVersion(t *testing.T) {
	srv := newTestServer(t, seeded)
	if code, body, _ := get(t, srv.Client(), srv.URL+"/healthz"); code != 200 || body != "ok" {
		t.Errorf("healthz: %d %q", code, body)
	}

	_, body, _ := get(t, srv.Client(), srv.URL+"/version")
	var v map[string]string
	if err := json.Unmarshal([]byte(body), &v); err != nil || v["version"] != "0.1.0" {
		t.Errorf("version: %q (%v)", body, err)
	}

	down := newTestServer(t, fakeStore{pingErr: errors.New("off")})
	if code, _, _ := get(t, down.Client(), down.URL+"/healthz"); code != http.StatusServiceUnavailable {
		t.Errorf("healthz com banco fora: status %d", code)
	}
}

func TestStaticFiles(t *testing.T) {
	srv := newTestServer(t, seeded)
	for _, p := range []string{"/static/css/app.css", "/static/css/tokens.css", "/static/favicon.svg"} {
		code, _, h := get(t, srv.Client(), srv.URL+p)
		if code != http.StatusOK || h.Get("Cache-Control") == "" {
			t.Errorf("%s: status %d, cache %q", p, code, h.Get("Cache-Control"))
		}
	}
}

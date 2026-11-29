package web

// MenuSection é um bloco do menu lateral, com um título (ex.: "Início")
// e os itens abaixo dele. Cada seção nova ganha seu próprio divisor.
type MenuSection struct {
	Label string
	Items []MenuItem
}

// MenuItem aponta para /app/{Slug}. O título e o texto da página vêm da
// tabela pages; Label é só o nome que aparece no menu.
// Icon aceita os nomes desenhados em templates/partials.html ("home", "info").
type MenuItem struct {
	Slug  string
	Label string
	Icon  string
}

// Menu é o menu lateral do app. Para criar uma seção, adicione um
// MenuSection; para criar uma página, adicione um MenuItem e uma linha
// com o mesmo slug na tabela pages.
var Menu = []MenuSection{
	{
		Label: "Início",
		Items: []MenuItem{
			{Slug: "hello", Label: "Hello world", Icon: "home"},
		},
	},
	{
		Label: "Informações",
		Items: []MenuItem{
			{Slug: "sobre", Label: "Sobre", Icon: "info"},
		},
	},
}

package page

import (
	"bytes"
	"flag"
	"fmt"
	"html"
	"os"
	"strings"
	"testing"

	"github.com/alx-chuong/mcpstet/internal/demo"
	"github.com/alx-chuong/mcpstet/internal/display"
)

var update = flag.Bool("update", false, "write the picture of the README again")

// The README shows the first screen of the demo's frozen-tool review.
func TestReadmePicture(t *testing.T) {
	const file = "../../docs/images/review.svg"
	c, err := demo.Find(demo.Attack)
	if err != nil {
		t.Fatal(err)
	}
	result, err := demo.Check(c.Before, c.After)
	if err != nil {
		t.Fatal(err)
	}
	want := picture(t, describe(result.Review, About{Command: GuardReview, App: "Claude Code"}))
	if *update {
		if err := os.WriteFile(file, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil || !bytes.Contains(readme, []byte(`src="docs/images/review.svg"`)) {
		t.Error("the README does not show the picture", err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want) {
		t.Error("the page changed: run go test ./internal/page -run TestReadmePicture -update, look at the picture, and read the text next to it in the README")
	}
}

// picture draws the summary and controls shown before the details are opened.
func picture(t *testing.T, c content) []byte {
	t.Helper()
	const width, height = 760, 630
	if len(c.Cards) != 1 || c.Digest != "" {
		t.Fatal("the picture can show only one card")
	}
	var b strings.Builder
	p := func(format string, texts ...any) {
		for i, s := range texts {
			texts[i] = html.EscapeString(s.(string))
		}
		fmt.Fprintf(&b, format, texts...)
	}
	names := func(list []string) {
		for i, n := range list {
			if i > 0 {
				p(", ")
			}
			p(`<span class="name">%s</span>`, n)
		}
	}

	p(`<header><div class="wide"><strong>MCPstet</strong><span class="soft">%s</span></div></header>`+"\n", c.Step)
	words := func(s sentence) {
		for i, text := range strings.Split(s.Text, "%q") {
			if i > 0 {
				names(s.Names[i-1 : i])
			}
			p("%s", text)
		}
	}
	p(`<main><div class="wide" id="view"><p class="level %s">%s</p><div><h1>%s</h1><p class="lead">`, string(c.Level), c.Label, c.Title)
	words(c.Lead)
	p("</p></div>\n")
	for _, n := range c.Notes {
		if n.Label != "" || len(n.Tools) > 0 {
			t.Fatalf("the picture cannot show the note %+v", n)
		}
		p(`<p class="tell">%s.</p>`+"\n", strings.TrimSuffix(n.Text, "."))
	}

	pieces := func(list []display.Piece) {
		for _, piece := range list {
			open, end := map[string]string{"": "", "+": "<ins>", "-": "<del>"}[piece.Op], map[string]string{"": "", "+": "</ins>", "-": "</del>"}[piece.Op]
			if piece.Risk != "" {
				open, end = open+`<mark class="`+piece.Risk+`">`, "</mark>"+end
			}
			p(open+"%s"+end, piece.Text)
		}
	}
	p(`<dl class="answers high">`)
	for _, a := range c.Answers {
		if a.More != "" {
			t.Fatalf("the picture cannot show %+v", a)
		}
		p(`<div><dt>%s</dt><dd class="%s">`, a.Question, map[bool]string{true: "review"}[len(a.Places) > 0])
		for _, l := range a.Lines {
			p(`<p class="%s">`, string(l.Level))
			words(l)
			p(`</p>`)
		}
		for _, w := range a.Places {
			p(`<div class="part"><h3>`)
			words(w.Label)
			p(`</h3><div class="server">`)
			pieces(w.Pieces)
			p(`</div></div>`)
		}
		p("</dd></div>\n")
	}
	if c.Main != "no" {
		t.Fatal("the picture cannot suggest ", c.Main)
	}
	p(`</dl><div class="acts"><button class="main">%s</button><button>%s</button><button>%s</button></div>`+"\n", c.No, c.Show, c.Yes)
	p("</div></main>\n")

	var styles []byte
	for _, name := range []string{"files/page.css", "files/cards.css"} {
		css, err := Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		styles = append(styles, bytes.ReplaceAll(css, []byte("\r\n"), []byte("\n"))...)
	}
	return fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%[1]d" height="%[2]d" role="img" aria-labelledby="title">
<title id="title">MCPstet's review of a dangerous change, as a page in the browser</title>
<style><![CDATA[
%[3]s
.picture { height: %[2]dpx; display: flex; flex-direction: column; overflow: hidden; background: var(--page); color: var(--text); font: 1rem/1.55 system-ui, sans-serif; border: 1px solid var(--line); border-radius: .75rem; }
.picture main { overflow: hidden; }
]]></style>
<foreignObject width="%[1]d" height="%[2]d"><div xmlns="http://www.w3.org/1999/xhtml" class="picture">
%[4]s
</div></foreignObject>
</svg>
`, width, height, styles, b.String())
}

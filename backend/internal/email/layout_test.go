package email

import (
	"strings"
	"testing"
)

func sample() Content {
	return Content{
		Brand:     "Wenhao",
		Preheader: "Invoice INV-1 for 100.00 USD.",
		Heading:   "Invoice INV-1",
		Greeting:  "Hi Acme,",
		Intro:     []string{"First line\nsecond line"},
		Summary: []Row{
			{Label: "Invoice number", Value: "INV-1"},
			{Label: "Amount due", Value: "100.00 USD", Strong: true},
		},
		Action:  &Action{Label: "Open", URL: "https://app.example/x?a=1&b=2"},
		Outro:   []string{"Thanks."},
		SignOff: []string{"Kind regards,", "Wenhao"},
		Footer:  "Wenhao\nJl. Example 1",
	}
}

func TestComposeText(t *testing.T) {
	t.Parallel()
	text, _ := Compose(sample())
	want := "Hi Acme,\n\n" +
		"First line\nsecond line\n\n" +
		"Invoice number: INV-1\nAmount due: 100.00 USD\n\n" +
		"Open:\nhttps://app.example/x?a=1&b=2\n\n" +
		"Thanks.\n\n" +
		"Kind regards,\nWenhao\n\n" +
		"--\nWenhao\nJl. Example 1\n"
	if text != want {
		t.Errorf("text %q, want %q", text, want)
	}
}

func TestComposeHTML(t *testing.T) {
	t.Parallel()
	_, html := Compose(sample())
	for _, want := range []string{
		"<!DOCTYPE html>",
		`<img src="cid:logo" width="150" height="30" alt="Wenhao"`,
		"Invoice INV-1</h1>",
		"First line<br>second line</p>",
		"font-weight:700;\">100.00 USD</td>",
		`<a href="https://app.example/x?a=1&amp;b=2"`,
		"Kind regards,<br>Wenhao</p>",
		"Wenhao<br>Jl. Example 1</td>",
		"Invoice INV-1 for 100.00 USD.</div>",
		// On a phone the summary stacks each label above its value.
		"@media only screen and (max-width:600px)",
		`<td class="sl" style=`,
		`<td class="sv" align="right"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("html lacks %q", want)
		}
	}
}

// Every value is escaped in the HTML and left as is in the text; a URL that
// is not http(s) is neutralised.
func TestComposeEscapes(t *testing.T) {
	t.Parallel()
	evil := `<script>alert("x")</script> & Co`
	c := Content{
		Brand: evil, Greeting: "Hi " + evil + ",", Intro: []string{evil},
		Summary: []Row{{Label: evil, Value: evil, URL: "javascript:alert(1)"}},
		Action:  &Action{Label: evil, URL: "javascript:alert(1)"},
	}
	text, html := Compose(c)
	if strings.Contains(html, "<script>") || strings.Contains(html, `href="javascript:`) || !strings.Contains(html, `href="#ZgotmplZ"`) {
		t.Errorf("html not escaped:\n%s", html)
	}
	if !strings.Contains(html, "&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt; &amp; Co") {
		t.Errorf("html lacks the escaped value:\n%s", html)
	}
	if !strings.Contains(text, "Hi "+evil+",") {
		t.Errorf("text should keep the value as is:\n%s", text)
	}
}

func TestComposeDefaultsBrandAndSkipsEmptyParts(t *testing.T) {
	t.Parallel()
	text, html := Compose(Content{Intro: []string{"Only this."}})
	if text != "Only this.\n" {
		t.Errorf("text %q", text)
	}
	if !strings.Contains(html, `alt="`+AppName+`"`) || strings.Contains(html, "<h1") || strings.Contains(html, "<table role=\"presentation\" width=\"100%\" cellpadding=\"0\" cellspacing=\"0\" border=\"0\" style=\"margin:8px") {
		t.Errorf("html %s", html)
	}
}

// A custom message is the text body as written; its paragraphs and line
// breaks carry into the HTML.
func TestBuildCustom(t *testing.T) {
	t.Parallel()
	msg := "Hi Bob,\r\n\r\nLine one\r\nline two\r\n\r\n\r\nBye <3"
	m := BuildCustom("Subject", Content{Brand: "Wenhao", Intro: []string{"ignored"}}, msg)
	text, html := m.Text, m.HTML
	if text != msg {
		t.Errorf("text %q", text)
	}
	for _, want := range []string{">Hi Bob,</p>", ">Line one<br>line two</p>", ">Bye &lt;3</p>", `alt="Wenhao"`} {
		if !strings.Contains(html, want) {
			t.Errorf("html lacks %q:\n%s", want, html)
		}
	}
}

// Every built message carries the wordmark as the inline image the header
// shows, and the HTML points at it.
func TestBuildAttachesLogo(t *testing.T) {
	t.Parallel()
	m := Build("Hello", Content{Brand: "Wenhao", Intro: []string{"Hi."}})
	if m.Subject != "Hello" || len(m.Attachments) != 1 {
		t.Fatalf("message %+v", m)
	}
	a := m.Attachments[0]
	if a.ContentID != LogoCID || a.ContentType != "image/png" || a.Filename != "logo.png" || !strings.HasPrefix(string(a.Content), "\x89PNG") {
		t.Errorf("logo attachment %q %q %q", a.Filename, a.ContentType, a.ContentID)
	}
	if !strings.Contains(m.HTML, `src="cid:`+LogoCID+`"`) {
		t.Errorf("html does not show the logo:\n%s", m.HTML)
	}
}

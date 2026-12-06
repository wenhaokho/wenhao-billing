package email

import (
	"bytes"
	_ "embed"
	"html/template"
	"strings"
)

// AppName is the product's name, the brand of the emails that are not sent
// on the business's behalf (password reset, staff notices).
const AppName = "wenhao-billing"

// Content is one email's body. Compose builds both the plain-text and the
// HTML body from it, so the two always say the same thing.
type Content struct {
	// Brand heads the email: the business's name, or AppName when empty.
	Brand string
	// Preheader is the inbox preview line; it is hidden in the body.
	Preheader string
	// Heading is the title above the greeting; it is not in the text body.
	Heading  string
	Greeting string
	// Intro paragraphs come before the summary; a newline inside one is a
	// line break.
	Intro []string
	// Summary is a card of label and value rows.
	Summary []Row
	// Action is a button below the summary; nil is none.
	Action *Action
	// Outro paragraphs come after the button.
	Outro []string
	// SignOff lines close the message ("Kind regards," and a name).
	SignOff []string
	// Footer is the small print under the card.
	Footer string
}

// Row is one line of the summary card. URL, when set, links the label.
// Strong sets the value in bold (the amount to pay).
type Row struct {
	Label, Value, URL string
	Strong            bool
}

// Action is a call-to-action button. URL must be http or https.
type Action struct {
	Label, URL string
}

//go:embed layout.html
var layoutHTML string

var layout = template.Must(template.New("email").Funcs(template.FuncMap{
	"lines": func(s string) []string { return strings.Split(s, "\n") },
}).Parse(layoutHTML))

// Compose renders c as a plain-text body and an HTML body.
func Compose(c Content) (text, html string) {
	if c.Brand == "" {
		c.Brand = AppName
	}
	return composeText(c), composeHTML(c)
}

// ComposeMessage wraps a message the user wrote (a custom email body) in the
// branded layout. The text body is the message exactly as written.
func ComposeMessage(brand, message string) (text, html string) {
	c := Content{Brand: brand}
	for _, p := range strings.Split(strings.ReplaceAll(message, "\r\n", "\n"), "\n\n") {
		if p = strings.Trim(p, "\n"); p != "" {
			c.Intro = append(c.Intro, p)
		}
	}
	_, html = Compose(c)
	return message, html
}

func composeText(c Content) string {
	var blocks []string
	if c.Greeting != "" {
		blocks = append(blocks, c.Greeting)
	}
	blocks = append(blocks, c.Intro...)
	if len(c.Summary) > 0 {
		rows := make([]string, 0, len(c.Summary))
		for _, r := range c.Summary {
			line := r.Label + ": " + r.Value
			if r.URL != "" {
				line += "\n  " + r.URL
			}
			rows = append(rows, line)
		}
		blocks = append(blocks, strings.Join(rows, "\n"))
	}
	if c.Action != nil {
		blocks = append(blocks, c.Action.Label+":\n"+c.Action.URL)
	}
	blocks = append(blocks, c.Outro...)
	if len(c.SignOff) > 0 {
		blocks = append(blocks, strings.Join(c.SignOff, "\n"))
	}
	if c.Footer != "" {
		blocks = append(blocks, "--\n"+c.Footer)
	}
	return strings.Join(blocks, "\n\n") + "\n"
}

func composeHTML(c Content) string {
	var b bytes.Buffer
	// The template and its data are fixed shapes of strings: it cannot fail.
	if err := layout.Execute(&b, c); err != nil {
		panic("email: layout: " + err.Error())
	}
	return b.String()
}

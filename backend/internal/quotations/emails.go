package quotations

import (
	"github.com/wenhaokho/wenhao-billing/backend/internal/email"
	"github.com/wenhaokho/wenhao-billing/backend/internal/pdf"
)

// quotationEmail is the email that sends a quotation to its customer, with
// the PDF attached by the caller. subject and message are the sender's own;
// an empty one is the default. A custom message is the text body as
// written, in the business's branded layout.
func quotationEmail(data pdf.QuotationData, subject, message string) (subj, text, html string) {
	q := data.Quotation
	number := ""
	if q.QuotationNumber != nil {
		number = *q.QuotationNumber
	}
	subj = subject
	if subj == "" {
		subj = "Quotation"
		if number != "" {
			subj = "Quotation " + number
		}
	}
	brand, footer := pdf.EmailBrand(data.Business)
	if message != "" {
		text, html = email.ComposeMessage(brand, message)
		return subj, text, html
	}

	greeting := "Hi there,"
	if data.Customer != nil && data.Customer.Name != "" {
		greeting = "Hi " + data.Customer.Name + ","
	}
	total := pdf.FmtAmount(q.Amount, q.Currency)
	var rows []email.Row
	if number != "" {
		rows = append(rows, email.Row{Label: "Quotation number", Value: number})
	}
	if q.IssueDate.Valid {
		rows = append(rows, email.Row{Label: "Issue date", Value: pdf.FmtDate(q.IssueDate)})
	}
	if q.ValidUntil.Valid {
		rows = append(rows, email.Row{Label: "Valid until", Value: pdf.FmtDate(q.ValidUntil)})
	}
	rows = append(rows, email.Row{Label: "Total", Value: total, Strong: true})

	ref := "our quotation"
	if number != "" {
		ref = "our quotation " + number
	}
	preheader := "Quotation for " + total
	if number != "" {
		preheader = "Quotation " + number + " for " + total
	}
	if q.ValidUntil.Valid {
		preheader += ", valid until " + pdf.FmtDate(q.ValidUntil)
	}
	text, html = email.Compose(email.Content{
		Brand:     brand,
		Preheader: preheader + ".",
		Heading:   subj,
		Greeting:  greeting,
		Intro:     []string{"Thank you for your interest. Please find attached " + ref + "; a summary is below."},
		Summary:   rows,
		Outro: []string{
			"The full quotation, with the scope and terms, is attached as a PDF.",
			"To go ahead, or if you have any questions, simply reply to this email.",
		},
		SignOff: pdf.SignOff(brand),
		Footer:  footer,
	})
	return subj, text, html
}

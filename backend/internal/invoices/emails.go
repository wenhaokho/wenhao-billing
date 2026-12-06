package invoices

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/wenhaokho/wenhao-billing/backend/internal/email"
	"github.com/wenhaokho/wenhao-billing/backend/internal/pdf"
	"github.com/wenhaokho/wenhao-billing/backend/internal/withholding"
)

// InvoiceEmail is the email that sends an invoice to its customer, with the
// PDF attached by the caller. subject and message are the sender's own; an
// empty one is the default. A custom message is the text body as written,
// in the business's branded layout.
func InvoiceEmail(data pdf.InvoiceData, subject, message string) (subj, text, html string) {
	inv := data.Invoice
	number := ""
	if inv.InvoiceNumber != nil {
		number = *inv.InvoiceNumber
	}
	subj = subject
	if subj == "" {
		subj = "Invoice"
		if number != "" {
			subj = "Invoice " + number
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
	due := withholding.ExpectedCash(inv.BalanceDue, inv.WhtAmount, inv.WhtBooked)
	dueText := pdf.FmtAmount(due, inv.Currency)
	withheld := inv.WhtType != "NONE" && inv.WhtType != ""

	var rows []email.Row
	if number != "" {
		rows = append(rows, email.Row{Label: "Invoice number", Value: number})
	}
	if inv.IssueDate.Valid {
		rows = append(rows, email.Row{Label: "Issue date", Value: pdf.FmtDate(inv.IssueDate)})
	}
	if inv.DueDate.Valid {
		rows = append(rows, email.Row{Label: "Due date", Value: pdf.FmtDate(inv.DueDate)})
	}
	if !due.Equal(inv.Amount) {
		rows = append(rows, email.Row{Label: "Invoice total", Value: pdf.FmtAmount(inv.Amount, inv.Currency)})
	}
	dueLabel := "Amount due"
	if withheld {
		dueLabel = "Amount to transfer (after withholding tax)"
	}
	rows = append(rows, email.Row{Label: dueLabel, Value: dueText, Strong: true})

	ref := "our invoice"
	if number != "" {
		ref = "invoice " + number
	}
	preheader := "Invoice for " + dueText
	if number != "" {
		preheader = "Invoice " + number + " for " + dueText
	}
	if inv.DueDate.Valid {
		preheader += ", due " + pdf.FmtDate(inv.DueDate)
	}
	text, html = email.Compose(email.Content{
		Brand:     brand,
		Preheader: preheader + ".",
		Heading:   subj,
		Greeting:  greeting,
		Intro:     []string{"Thank you for your business. Please find attached " + ref + "; a summary is below."},
		Summary:   rows,
		Outro: []string{
			"The full invoice, with our payment details, is attached as a PDF.",
			"If you have any questions about this invoice, simply reply to this email.",
		},
		SignOff: pdf.SignOff(brand),
		Footer:  footer,
	})
	return subj, text, html
}

// ReminderEmail is the payment reminder for an invoice with outstanding
// (the cash still to transfer) left to pay, as of now.
func ReminderEmail(data pdf.InvoiceData, outstanding decimal.Decimal, now time.Time) (subj, text, html string) {
	inv := data.Invoice
	number := ""
	if inv.InvoiceNumber != nil {
		number = *inv.InvoiceNumber
	}
	subj, ref := "Payment reminder", "your invoice"
	if number != "" {
		subj, ref = "Payment reminder: invoice "+number, "invoice "+number
	}
	brand, footer := pdf.EmailBrand(data.Business)
	greeting := "Hi there,"
	if data.Customer != nil && data.Customer.Name != "" {
		greeting = "Hi " + data.Customer.Name + ","
	}
	amount := pdf.FmtAmount(outstanding, inv.Currency)

	intro := "This is a friendly reminder that " + ref + " has an outstanding balance of " + amount + "."
	if inv.DueDate.Valid {
		today := now.UTC().Format("2006-01-02")
		if inv.DueDate.Time.Format("2006-01-02") < today {
			intro = "This is a friendly reminder that " + ref + " was due on " + pdf.FmtDate(inv.DueDate) +
				" and still has an outstanding balance of " + amount + "."
		} else {
			intro = "This is a friendly reminder that " + ref + " is due on " + pdf.FmtDate(inv.DueDate) +
				", with an outstanding balance of " + amount + "."
		}
	}
	var rows []email.Row
	if number != "" {
		rows = append(rows, email.Row{Label: "Invoice number", Value: number})
	}
	if inv.IssueDate.Valid {
		rows = append(rows, email.Row{Label: "Issue date", Value: pdf.FmtDate(inv.IssueDate)})
	}
	if inv.DueDate.Valid {
		rows = append(rows, email.Row{Label: "Due date", Value: pdf.FmtDate(inv.DueDate)})
	}
	rows = append(rows, email.Row{Label: "Outstanding balance", Value: amount, Strong: true})

	text, html = email.Compose(email.Content{
		Brand:     brand,
		Preheader: "Outstanding balance of " + amount + " on " + ref + ".",
		Heading:   "Payment reminder",
		Greeting:  greeting,
		Intro:     []string{intro},
		Summary:   rows,
		Outro: []string{
			"We'd be grateful if you could arrange payment at your earliest convenience. " +
				"If you've already paid, thank you, and please disregard this reminder.",
			"If you have any questions or need another copy of the invoice, simply reply to this email.",
		},
		SignOff: pdf.SignOff(brand),
		Footer:  footer,
	})
	return subj, text, html
}

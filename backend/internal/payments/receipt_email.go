package payments

import (
	"github.com/wenhaokho/wenhao-billing/backend/internal/email"
	"github.com/wenhaokho/wenhao-billing/backend/internal/pdf"
)

// receiptEmail is the email that sends a payment's receipt (reference ref)
// to the customer, with the PDF attached by the caller. number is the
// invoice's number, "" when it has none; the balance is the one right after
// the payment, as on the PDF.
func receiptEmail(r pdf.ReceiptData, customerName *string, number, ref string) (subj, text, html string) {
	pay, currency := r.Payment, r.Invoice.Currency
	subj, invRef := "Payment receipt", "your invoice"
	if number != "" {
		subj, invRef = "Payment receipt for invoice "+number, "invoice "+number
	}
	brand, footer := pdf.EmailBrand(r.Business)
	greeting := "Hi there,"
	if customerName != nil && *customerName != "" {
		greeting = "Hi " + *customerName + ","
	}
	paid := FormatAmount(pay.Amount, pay.Currency)
	date := pdf.FmtDate(pay.PaymentDate)

	rows := []email.Row{{Label: "Receipt number", Value: ref}}
	if number != "" {
		rows = append(rows, email.Row{Label: "Invoice number", Value: number})
	}
	rows = append(rows,
		email.Row{Label: "Payment date", Value: date},
		email.Row{Label: "Amount received", Value: paid, Strong: true},
	)
	if r.BalanceAfter.IsPositive() {
		rows = append(rows, email.Row{Label: "Remaining balance", Value: FormatAmount(r.BalanceAfter, currency)})
	} else {
		rows = append(rows, email.Row{Label: "Invoice status", Value: "Paid in full"})
	}

	text, html = email.Compose(email.Content{
		Brand:     brand,
		Preheader: "We received your payment of " + paid + ". Thank you.",
		Heading:   "Payment received",
		Greeting:  greeting,
		Intro:     []string{"Thank you for your payment. We have received " + paid + " against " + invRef + " on " + date + "."},
		Summary:   rows,
		Outro: []string{
			"A PDF receipt is attached for your records.",
			"If anything here doesn't look right, simply reply to this email.",
		},
		SignOff: pdf.SignOff(brand),
		Footer:  footer,
	})
	return subj, text, html
}

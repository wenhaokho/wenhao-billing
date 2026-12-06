package invoices

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/wenhaokho/wenhao-billing/backend/internal/customers/customersdb"
	"github.com/wenhaokho/wenhao-billing/backend/internal/invoices/invoicesdb"
	"github.com/wenhaokho/wenhao-billing/backend/internal/pdf"
)

func reminderData(due string) pdf.InvoiceData {
	number := "INV-7"
	inv := invoicesdb.Invoice{InvoiceNumber: &number, Currency: "USD", Amount: decimal.RequireFromString("250")}
	if due != "" {
		d, _ := time.Parse("2006-01-02", due)
		inv.DueDate = pgtype.Date{Time: d, Valid: true}
	}
	return pdf.InvoiceData{Invoice: inv, Customer: &customersdb.Customer{Name: "Acme"}}
}

// The reminder's opening line says whether the invoice is overdue as of now.
func TestReminderEmailDueWording(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 6, 23, 0, 0, 0, time.UTC)
	amount := decimal.RequireFromString("250")
	for _, tc := range []struct{ due, want string }{
		{"2026-12-05", "invoice INV-7 was due on 05 Dec 2026 and still has an outstanding balance of 250.00 USD."},
		{"2026-12-06", "invoice INV-7 is due on 06 Dec 2026, with an outstanding balance of 250.00 USD."},
		{"", "invoice INV-7 has an outstanding balance of 250.00 USD."},
	} {
		m := ReminderEmail(reminderData(tc.due), pdf.Branding(nil), amount, now)
		subj, text, html := m.Subject, m.Text, m.HTML
		if subj != "Payment reminder: invoice INV-7" || !strings.HasPrefix(text, "Hi Acme,\n\n") || !strings.Contains(text, tc.want) {
			t.Errorf("due %q: subject %q text %q", tc.due, subj, text)
		}
		if !strings.Contains(html, "Payment reminder</h1>") {
			t.Errorf("due %q: html %q", tc.due, html)
		}
	}
}

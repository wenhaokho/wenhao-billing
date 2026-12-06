package invoices

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/wenhaokho/wenhao-billing/backend/internal/email"
	"github.com/wenhaokho/wenhao-billing/backend/internal/invoices/invoicesdb"
	"github.com/wenhaokho/wenhao-billing/backend/internal/pdf"
)

// EmailNotifier mails the recurring-drafts digest to every user
// (notify_users_of_new_drafts, draft_notifications.py). It is best effort:
// a failure is logged and the next recipient is still tried.
type EmailNotifier struct {
	Q *invoicesdb.Queries
	// DB reads the business's name for the header; nil leaves the default.
	DB         pdf.DBTX
	Sender     email.Sender
	AppBaseURL string
	Logger     *slog.Logger
}

// NotifyNewDrafts sends one digest per user; none is no mail.
func (n EmailNotifier) NotifyNewDrafts(ctx context.Context, drafts []DraftSummary) {
	if len(drafts) == 0 {
		return
	}
	logger := n.Logger
	if logger == nil {
		logger = slog.Default()
	}
	emails, err := n.Q.ListUserEmails(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "failed to list users for the new-drafts digest", "drafts", len(drafts), "err", err)
		return
	}
	brand := ""
	if n.DB != nil {
		if brand, err = pdf.LoadBrand(ctx, n.DB); err != nil {
			logger.ErrorContext(ctx, "new-drafts digest: business name unavailable", "err", err)
		}
	}
	subject, text, htmlBody := BuildDraftsDigest(drafts, n.AppBaseURL, brand)
	for _, to := range emails {
		if err := n.Sender.Send(ctx, email.Message{To: to, Subject: subject, Text: text, HTML: htmlBody, Attachments: []email.Attachment{email.LogoAttachment()}}); err != nil {
			logger.ErrorContext(ctx, fmt.Sprintf("failed to notify %s about %d new drafts", to, len(drafts)), "err", err)
		}
	}
}

// BuildDraftsDigest is build_recurring_drafts_email (email.py:152-193). The
// amount is pdf.FmtAmount (Go change 3: IDR has no decimals) and the
// HTML escapes every value (Go change 7). Both bodies come from
// email.Compose, with a link to the Awaiting Finalization queue (/queue);
// brand heads it (the business's name; "" is email.AppName).
func BuildDraftsDigest(drafts []DraftSummary, appBaseURL, brand string) (subject, text, htmlBody string) {
	n := len(drafts)
	s := "s"
	if n == 1 {
		s = ""
	}
	need := "need"
	if n == 1 {
		need = "needs"
	}
	subject = fmt.Sprintf("%d draft invoice%s awaiting your approval", n, s)
	base := strings.TrimRight(appBaseURL, "/")

	rows := make([]email.Row, 0, n)
	for _, d := range drafts {
		name := "(unknown customer)"
		if d.CustomerName != nil {
			name = *d.CustomerName
		}
		rows = append(rows, email.Row{
			Label: fmt.Sprintf("%s · %s · cycle %s", d.InvoiceNumber, name, d.CycleDate),
			Value: pdf.FmtAmount(d.Amount, d.Currency),
			URL:   fmt.Sprintf("%s/invoices/%s/edit", base, d.InvoiceID),
		})
	}
	// The template escapes every value (Go change 7).
	text, htmlBody = email.Compose(email.Content{
		Brand:     brand,
		Preheader: fmt.Sprintf("%d draft invoice%s from the recurring billing scan %s your review.", n, s, need),
		Heading:   fmt.Sprintf("%d draft invoice%s awaiting approval", n, s),
		Greeting:  "Hi,",
		Intro:     []string{fmt.Sprintf("The recurring billing scan generated %d draft invoice%s that %s your review and approval:", n, s, need)},
		Summary:   rows,
		Action:    &email.Action{Label: "Open the Awaiting Finalization queue", URL: base + "/queue"},
		Outro:     []string{"Each invoice stays in the Awaiting Finalization queue until you approve and issue it."},
		Footer:    "You're receiving this because you're a user of " + email.AppName + ".",
	})
	return subject, text, htmlBody
}

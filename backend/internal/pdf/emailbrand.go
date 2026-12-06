package pdf

import (
	"strings"

	"github.com/wenhaokho/wenhao-billing/backend/internal/business/businessdb"
)

// EmailBrand is how an email to a customer names the business: name heads
// the email and signs it, and footer is the name, the address and the
// contact details, one per line. A missing profile or field is left out.
func EmailBrand(b *businessdb.BusinessProfile) (name, footer string) {
	if b == nil {
		return "", ""
	}
	name = strings.TrimSpace(deref(b.Name))
	lines := []string{}
	if name != "" {
		lines = append(lines, name)
	}
	if a := strings.TrimSpace(deref(b.Address)); a != "" {
		lines = append(lines, strings.ReplaceAll(a, "\r\n", "\n"))
	}
	var contact []string
	for _, c := range []*string{b.ContactEmail, b.ContactPhone} {
		if v := strings.TrimSpace(deref(c)); v != "" {
			contact = append(contact, v)
		}
	}
	if len(contact) > 0 {
		lines = append(lines, strings.Join(contact, " · "))
	}
	return name, strings.Join(lines, "\n")
}

// SignOff closes an email to a customer: "Kind regards," and the business's
// name when it has one.
func SignOff(name string) []string {
	if name == "" {
		return []string{"Kind regards,"}
	}
	return []string{"Kind regards,", name}
}

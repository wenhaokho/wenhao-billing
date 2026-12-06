package pdf

import (
	"testing"

	"github.com/wenhaokho/wenhao-billing/backend/internal/business/businessdb"
)

func TestEmailBrand(t *testing.T) {
	t.Parallel()
	s := func(v string) *string { return &v }
	name, footer := EmailBrand(&businessdb.BusinessProfile{
		Name: s(" Wenhao "), Address: s("Jl. Example 1\r\nBatam"), ContactEmail: s("hi@wenhao.example"), ContactPhone: s("+62 1"),
	})
	if name != "Wenhao" || footer != "Wenhao\nJl. Example 1\nBatam\nhi@wenhao.example · +62 1" {
		t.Errorf("name %q footer %q", name, footer)
	}
	name, footer = EmailBrand(&businessdb.BusinessProfile{ContactPhone: s("+62 1")})
	if name != "" || footer != "+62 1" {
		t.Errorf("name %q footer %q", name, footer)
	}
	if name, footer = EmailBrand(nil); name != "" || footer != "" {
		t.Errorf("nil profile: %q %q", name, footer)
	}
	if got := SignOff(""); len(got) != 1 || got[0] != "Kind regards," {
		t.Errorf("sign-off %q", got)
	}
}

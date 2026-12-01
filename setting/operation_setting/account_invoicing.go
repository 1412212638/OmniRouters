package operation_setting

import (
	"os"
	"strings"
)

// Preparation records new eligible payments and allows backfilling verified
// payments and prior invoices before opening applications to users.
func IsAccountInvoicingAdminEnabled() bool {
	switch accountInvoicingMode() {
	case "prepare", "enabled":
		return true
	default:
		return false
	}
}

func IsAccountInvoicingEnabled() bool {
	return accountInvoicingMode() == "enabled"
}

func accountInvoicingMode() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("ACCOUNT_INVOICING_MODE")))
}

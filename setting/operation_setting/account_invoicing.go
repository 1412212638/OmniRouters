package operation_setting

import (
	"os"
	"strings"

	"github.com/QuantumNous/new-api/common"
)

const AccountInvoicingModeOption = "AccountInvoicingMode"

func DefaultAccountInvoicingMode() string {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("ACCOUNT_INVOICING_MODE")))
	if IsValidAccountInvoicingMode(mode) {
		return mode
	}
	return "disabled"
}

func IsValidAccountInvoicingMode(mode string) bool {
	return mode == "disabled" || mode == "prepare" || mode == "enabled"
}

func AccountInvoicingMode() string {
	common.OptionMapRWMutex.RLock()
	mode, exists := common.OptionMap[AccountInvoicingModeOption]
	common.OptionMapRWMutex.RUnlock()
	if !exists {
		return DefaultAccountInvoicingMode()
	}
	return mode
}

func IsAccountInvoicingAdminEnabled() bool {
	mode := AccountInvoicingMode()
	return mode == "prepare" || mode == "enabled"
}

func IsAccountInvoicingEnabled() bool { return AccountInvoicingMode() == "enabled" }

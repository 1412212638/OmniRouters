package service

import (
	"context"
	"crypto/hmac"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"github.com/samber/hot"
)

var ErrBillingPreviewSnapshot = errors.New("invalid billing preview snapshot")

// The browser can replay this scope and its display settings across pages and
// workers, including when the site's currency or rate changes before export.
type billingPreviewSnapshot struct {
	UserID         int
	OrganizationID int
	StartMonth     string
	EndMonth       string
	AsOf           int64
	Display        model.BillingExportDisplay
}

func NewBillingPreview(scope *model.BillingExport) (string, error) {
	scope.AsOf = time.Now().Unix()
	scope.Display = billingExportDisplaySnapshot()
	data, err := common.Marshal(billingPreviewSnapshot{
		UserID: scope.UserID, OrganizationID: scope.OrganizationID,
		StartMonth: scope.StartMonth, EndMonth: scope.EndMonth, AsOf: scope.AsOf, Display: scope.Display,
	})
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(data)
	return payload + "." + common.GenerateHMAC("billing-preview-v1:"+payload), nil
}

func RestoreBillingPreview(scope *model.BillingExport, asOf int64, token string) error {
	payload, signature, ok := strings.Cut(token, ".")
	if !ok || len(token) > 2048 || !hmac.Equal([]byte(signature), []byte(common.GenerateHMAC("billing-preview-v1:"+payload))) {
		return ErrBillingPreviewSnapshot
	}
	data, err := base64.RawURLEncoding.DecodeString(payload)
	var snapshot billingPreviewSnapshot
	if err != nil || common.Unmarshal(data, &snapshot) != nil || snapshot.UserID != scope.UserID ||
		snapshot.OrganizationID != scope.OrganizationID || snapshot.StartMonth != scope.StartMonth ||
		snapshot.EndMonth != scope.EndMonth || snapshot.AsOf != asOf || asOf <= 0 || asOf > time.Now().Unix() {
		return ErrBillingPreviewSnapshot
	}
	scope.AsOf, scope.Display = snapshot.AsOf, snapshot.Display
	return nil
}

// Cache only compact summaries. Large accounts can still page through every
// result, with request cancellation and the usual statement size limits.
var billingPreviewCache = hot.NewHotCache[string, billexport.Overview](hot.LRU, 32).Build()

func GetBillingPreview(ctx context.Context, scope model.BillingExport, snapshot string) (billexport.Overview, error) {
	if overview, found, _ := billingPreviewCache.Get(snapshot); found {
		return overview, nil
	}
	statement, err := loadBillingStatement(ctx, scope)
	if err != nil {
		return billexport.Overview{}, err
	}
	overview := statement.Overview()
	if len(overview.Orders)+len(overview.Models)+len(overview.Days) <= 1000 {
		billingPreviewCache.SetWithTTL(snapshot, overview, 2*time.Minute)
	}
	return overview, nil
}

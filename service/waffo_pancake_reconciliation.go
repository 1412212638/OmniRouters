package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/shopspring/decimal"
	pancake "github.com/waffo-com/waffo-pancake-sdk-go"
)

// Limit to two orders to detect ambiguous merchant references. Fetch one extra
// payment attempt so a truncated list is never mistaken for complete evidence.
const pancakeTopUpQuery = `query($store: String!, $ref: String!) {
  onetimeOrders(storeId: $store, filter: { orderMerchantExternalId: { eq: $ref } }, limit: 2) {
    id status orderMerchantExternalId
  }
  payments(filter: { orderMerchantExternalId: { eq: $ref } }, limit: 11) {
    id orderId status refundStatus orderMerchantExternalId amount { display currency }
    snapshotAmountDetails { currency subtotal taxAmount total }
  }
}`

type pancakeOrderRow struct {
	ID, Status, OrderMerchantExternalID string
}
type pancakePaymentRow struct {
	ID, OrderID, Status, RefundStatus, OrderMerchantExternalID string
	Amount                                                     struct{ Display, Currency string }
	SnapshotAmountDetails                                      struct{ Currency, Subtotal, TaxAmount, Total string }
}
type pancakeOrderLookup struct {
	OnetimeOrders []pancakeOrderRow
	Payments      []pancakePaymentRow
}

func QueryPancakeTopUp(ctx context.Context, order *model.TopUp) (string, error) {
	client, err := newWaffoPancakeClient()
	if err != nil {
		return "", err
	}
	return queryPancakeTopUp(ctx, client, order)
}

func queryPancakeTopUp(ctx context.Context, client *pancake.Client, order *model.TopUp) (string, error) {
	store := order.PancakeStoreID
	if store == "" {
		store = setting.WaffoPancakeStoreID
	}
	// A portal token binds both the local payer identity and the merchant key's
	// environment. A sandbox key cannot issue a token valid for this prod query.
	link, err := client.Auth.CreateCustomerPortalLink(ctx, pancake.CreateCustomerPortalLinkParams{
		StoreID: store, BuyerIdentity: WaffoPancakeBuyerIdentityFromUserID(order.UserId),
	})
	if err != nil {
		return "", err
	}
	portal, err := url.Parse(link.PortalURL)
	if err != nil || !strings.HasPrefix(portal.Fragment, "token=") || len(portal.Fragment) <= len("token=") {
		return "", errors.New("invalid Pancake portal credential")
	}
	customer := client.CustomerWithEnvironment(strings.TrimPrefix(portal.Fragment, "token="), pancake.EnvironmentProd)
	result, err := pancake.CustomerGraphQLQuery[pancakeOrderLookup](ctx, customer, pancake.GraphQLParams{
		Query: pancakeTopUpQuery, Variables: map[string]any{"store": store, "ref": order.TradeNo},
	})
	if err != nil {
		return "", err
	}
	if len(result.Errors) > 0 {
		return "", fmt.Errorf("Pancake order query: %s", result.Errors[0].Message)
	}
	return result.Data.state(order)
}

func (lookup pancakeOrderLookup) state(local *model.TopUp) (string, error) {
	if lookup.OnetimeOrders == nil || lookup.Payments == nil || len(lookup.OnetimeOrders) > 1 || len(lookup.Payments) > 10 {
		return "", errors.New("incomplete or ambiguous Pancake order evidence")
	}
	if len(lookup.OnetimeOrders) == 0 && len(lookup.Payments) == 0 {
		return common.TopUpStatusPending, nil
	}
	if len(lookup.OnetimeOrders) != 1 {
		return "", errors.New("payment without matching Pancake order")
	}
	order := lookup.OnetimeOrders[0]
	if order.OrderMerchantExternalID != local.TradeNo || order.ID == "" {
		return "", errors.New("Pancake order reference mismatch")
	}
	var succeeded, pending int
	for _, payment := range lookup.Payments {
		if payment.ID == "" || payment.OrderID != order.ID || payment.OrderMerchantExternalID != local.TradeNo {
			return "", errors.New("Pancake payment reference mismatch")
		}
		switch payment.Status {
		case "succeeded":
			detail := payment.SnapshotAmountDetails
			expected, expectedErr := decimal.NewFromString(detail.Total)
			charged, chargedErr := decimal.NewFromString(payment.Amount.Display)
			if payment.RefundStatus != "none" || payment.Amount.Currency != detail.Currency || expectedErr != nil || chargedErr != nil ||
				!expected.Equal(charged) || !pancakeAmountMatches(local, detail.Currency, detail.Total, detail.TaxAmount, detail.Subtotal) {
				return "", errors.New("Pancake payment amount, currency or refund status needs review")
			}
			succeeded++
		case "pending":
			pending++
		case "failed", "canceled":
		default:
			return "", errors.New("unknown Pancake payment status")
		}
	}
	switch {
	case (order.Status == "paid" || order.Status == "completed") && succeeded == 1 && pending == 0:
		return common.TopUpStatusSuccess, nil
	case order.Status == "canceled" && succeeded == 0 && pending == 0:
		return common.TopUpStatusExpired, nil
	case order.Status == "pending" && succeeded == 0:
		return common.TopUpStatusPending, nil
	default:
		return "", errors.New("Pancake order and payment statuses need review")
	}
}

// Waffo quotes the top-up before tax. Reproduce the two-decimal checkout
// amount and check the successful payment net of tax as well as its subtotal.
func pancakeAmountMatches(local *model.TopUp, currency, total, tax, subtotal string) bool {
	expected := decimal.NewFromFloat(local.Money).Round(2)
	gross, grossErr := decimal.NewFromString(total)
	taxes, taxErr := decimal.NewFromString(tax)
	if currency != "USD" || !expected.IsPositive() || grossErr != nil || taxErr != nil ||
		taxes.IsNegative() || !gross.Sub(taxes).Equal(expected) {
		return false
	}
	if subtotal == "" {
		return true // Older completed events carry the gross charge and tax only.
	}
	net, err := decimal.NewFromString(subtotal)
	return err == nil && net.Equal(expected)
}

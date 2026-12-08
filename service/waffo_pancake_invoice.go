package service

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	pancake "github.com/waffo-com/waffo-pancake-sdk-go"
)

// Invoice tokens are visible only to the merchant. Match the successful
// payment to the one-time order in the checkout store before releasing it.
const pancakeInvoiceQuery = `query($store: String!, $ref: String!) {
  onetimeOrders(storeId: $store, filter: { orderMerchantExternalId: { eq: $ref } }, limit: 2) {
    id orderMerchantExternalId
  }
  payments(filter: { orderMerchantExternalId: { eq: $ref }, status: { eq: "succeeded" } }, limit: 2) {
    id orderId orderMerchantExternalId status invoiceToken
  }
}`

type pancakeInvoiceLookup struct {
	OnetimeOrders []pancakeOrderRow
	Payments      []struct {
		ID, OrderID, OrderMerchantExternalID, Status, InvoiceToken string
	}
}

func WaffoPancakeTopUpInvoiceURL(ctx context.Context, order *model.TopUp) (string, error) {
	client, err := newWaffoPancakeClient()
	if err != nil {
		return "", err
	}
	return queryPancakeInvoice(ctx, client, order)
}

func queryPancakeInvoice(ctx context.Context, client *pancake.Client, order *model.TopUp) (string, error) {
	store := order.PancakeStoreID
	if store == "" {
		store = setting.WaffoPancakeStoreID
	}
	if store == "" || order.TradeNo == "" {
		return "", errors.New("missing Pancake invoice order reference")
	}
	result, err := pancake.GraphQLQuery[pancakeInvoiceLookup](ctx, client, pancake.GraphQLParams{
		Query: pancakeInvoiceQuery, Variables: map[string]any{"store": store, "ref": order.TradeNo},
	})
	if err != nil || len(result.Errors) > 0 {
		return "", errors.New("Pancake invoice lookup failed")
	}
	return result.Data.invoiceURL(order.TradeNo)
}

func (lookup pancakeInvoiceLookup) invoiceURL(ref string) (string, error) {
	if len(lookup.OnetimeOrders) != 1 || len(lookup.Payments) != 1 {
		return "", errors.New("no unique Pancake invoice payment")
	}
	order, payment := lookup.OnetimeOrders[0], lookup.Payments[0]
	if order.ID == "" || order.OrderMerchantExternalID != ref || payment.OrderID != order.ID ||
		payment.OrderMerchantExternalID != ref || payment.Status != "succeeded" ||
		!strings.HasPrefix(payment.ID, "PAY_") || strings.TrimSpace(payment.InvoiceToken) == "" {
		return "", errors.New("Pancake invoice payment does not match the order")
	}
	return "https://pancake.waffo.ai/invoice/" + url.PathEscape(payment.ID) + "?token=" + url.QueryEscape(payment.InvoiceToken), nil
}

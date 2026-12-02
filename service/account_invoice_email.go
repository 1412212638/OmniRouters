package service

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

const (
	accountInvoiceEmailPollInterval = 10 * time.Second
	accountInvoiceEmailLease        = 90 * time.Second
	accountInvoiceEmailSendTimeout  = 35 * time.Second
	accountInvoiceEmailDBTimeout    = 5 * time.Second
)

var accountInvoiceEmailWake = make(chan struct{}, 1)

func WakeAccountInvoiceEmailWorker() {
	select {
	case accountInvoiceEmailWake <- struct{}{}:
	default:
	}
}

func StartAccountInvoiceEmailWorker(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		runAccountInvoiceEmailWorker(ctx)
	}()
	return done
}

func runAccountInvoiceEmailWorker(ctx context.Context) {
	ticker := time.NewTicker(accountInvoiceEmailPollInterval)
	defer ticker.Stop()
	expireAccountInvoiceEmailClaims(ctx)
	for ctx.Err() == nil {
		if operation_setting.IsAccountInvoicingEnabled() && processAccountInvoiceEmail(ctx, common.SendEmailContext) {
			select {
			case <-ticker.C:
				expireAccountInvoiceEmailClaims(ctx)
			default:
			}
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-accountInvoiceEmailWake:
		case <-ticker.C:
			expireAccountInvoiceEmailClaims(ctx)
		}
	}
}

func expireAccountInvoiceEmailClaims(ctx context.Context) {
	if !operation_setting.IsAccountInvoicingEnabled() {
		return
	}
	expireCtx, cancel := context.WithTimeout(ctx, accountInvoiceEmailDBTimeout)
	defer cancel()
	if err := model.ExpireAccountInvoiceEmailClaims(expireCtx, time.Now().Unix()); err != nil && ctx.Err() == nil {
		common.SysError("could not expire invoice email delivery leases")
	}
}

func processAccountInvoiceEmail(ctx context.Context, send func(context.Context, string, string, string) error) bool {
	claimCtx, cancelClaim := context.WithTimeout(ctx, accountInvoiceEmailDBTimeout)
	delivery, err := model.ClaimAccountInvoiceEmail(claimCtx, time.Now().Add(accountInvoiceEmailLease).Unix())
	cancelClaim()
	if err != nil {
		if ctx.Err() == nil {
			common.SysError("could not claim invoice email delivery")
		}
		return false
	}
	if delivery == nil {
		return false
	}

	// Once claimed, finish the bounded attempt before closing the database at shutdown.
	sendCtx, cancelSend := context.WithTimeout(context.WithoutCancel(ctx), accountInvoiceEmailSendTimeout)
	errorCode := sendAccountInvoiceEmail(sendCtx, delivery.InvoiceID, send)
	cancelSend()
	finishCtx, cancelFinish := context.WithTimeout(context.WithoutCancel(ctx), accountInvoiceEmailDBTimeout)
	defer cancelFinish()
	if err := model.FinishAccountInvoiceEmail(finishCtx, *delivery, time.Now().Unix(), errorCode); err != nil {
		common.SysError(fmt.Sprintf("could not record invoice email delivery result: invoice_id=%d attempt=%d", delivery.InvoiceID, delivery.Attempts))
	}
	return true
}

func sendAccountInvoiceEmail(ctx context.Context, invoiceID int64, send func(context.Context, string, string, string) error) string {
	email, err := model.GetAccountInvoiceEmailRecipient(ctx, invoiceID)
	if err != nil {
		return model.AccountInvoiceEmailTransportFailed
	}
	if email == "" {
		return model.AccountInvoiceEmailMissing
	}
	common.OptionMapRWMutex.RLock()
	serverAddress := common.Interface2String(common.OptionMap["ServerAddress"])
	english := common.IsEmailLanguageEnglish()
	common.OptionMapRWMutex.RUnlock()
	link := accountInvoiceEmailLink(serverAddress, invoiceID)
	if link == "" {
		return model.AccountInvoiceEmailSiteURLInvalid
	}
	if !operation_setting.IsAccountInvoicingEnabled() {
		return model.AccountInvoiceEmailTransportFailed
	}
	subject, body := accountInvoiceReadyMail(link, english)
	if err := send(ctx, subject, email, body); err != nil {
		if errors.Is(err, common.ErrEmailDeliveryUncertain) {
			return model.AccountInvoiceEmailDeliveryUnknown
		}
		return model.AccountInvoiceEmailTransportFailed
	}
	return ""
}

func accountInvoiceEmailLink(serverAddress string, invoiceID int64) string {
	return notificationDetailLink(serverAddress, "account-invoices", "invoice", invoiceID)
}

func notificationDetailLink(serverAddress, path, parameter string, id int64) string {
	base, err := url.Parse(strings.TrimSpace(serverAddress))
	if id <= 0 || err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Hostname() == "" || base.User != nil {
		return ""
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/" + path
	base.RawPath, base.Fragment, base.RawFragment = "", "", ""
	base.RawQuery = url.Values{parameter: {strconv.FormatInt(id, 10)}}.Encode()
	base.ForceQuery = false
	return base.String()
}

func accountInvoiceReadyMail(link string, english bool) (string, string) {
	link = html.EscapeString(link)
	if english {
		return "Your invoice is ready", `<p>Your invoice is ready. <a href="` + link + `">Sign in to view and download it</a>.</p>`
	}
	return "您的发票已开具", `<p>您的发票已开具。请<a href="` + link + `">登录平台查看并下载发票</a>。</p>`
}

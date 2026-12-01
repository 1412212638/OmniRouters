package controller

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func accountInvoicePage(c *gin.Context) (int, int, bool) {
	page := common.GetPageQuery(c)
	if page.Page <= 0 || page.PageSize <= 0 || page.Page > int(^uint(0)>>1)/page.PageSize {
		handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
		return 0, 0, false
	}
	return page.GetStartIdx(), page.PageSize, true
}

func accountInvoiceQueryInt(c *gin.Context, key string) (int64, bool) {
	if value, exists := c.GetQuery(key); exists {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n <= 0 {
			handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
			return 0, false
		}
		return n, true
	}
	return 0, true
}

func accountInvoiceDateQuery(c *gin.Context) (int64, int64, bool) {
	start, ok := accountInvoiceQueryInt(c, "start_time")
	if !ok {
		return 0, 0, false
	}
	end, ok := accountInvoiceQueryInt(c, "end_time")
	return start, end, ok
}

func accountInvoiceViewerScope(c *gin.Context, admin bool) (int, int, bool) {
	if !admin {
		id := c.GetInt("id")
		if id <= 0 {
			accountInvoiceFailure(c, http.StatusUnauthorized, "invoice_forbidden", "Please sign in.")
			return 0, 0, false
		}
		return id, 0, true
	}
	role := c.GetInt("role")
	if role < common.RoleAdminUser {
		accountInvoiceFailure(c, http.StatusForbidden, "invoice_forbidden", "Administrator access is required.")
		return 0, 0, false
	}
	var userID int
	if value, exists := c.GetQuery("user_id"); exists {
		id, err := strconv.Atoi(value)
		if err != nil {
			handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
			return 0, 0, false
		}
		if !canAdministerAccountInvoiceUser(c, id) {
			return 0, 0, false
		}
		userID = id
	}
	if role == common.RoleRootUser {
		return userID, 0, true
	}
	return userID, role, true
}

func invoiceFundingFilter(c *gin.Context, admin bool) (model.AccountInvoiceFundingFilter, bool) {
	userID, roleBelow, ok := accountInvoiceViewerScope(c, admin)
	if !ok {
		return model.AccountInvoiceFundingFilter{}, false
	}
	start, end, ok := accountInvoiceDateQuery(c)
	return model.AccountInvoiceFundingFilter{UserID: userID, TargetRoleBelow: roleBelow, TradeNo: strings.TrimSpace(c.Query("trade_no")),
		Status: c.Query("status"), StartTime: start, EndTime: end}, ok
}

func readAccountInvoiceProfile(encrypted string) (*accountInvoiceProfile, error) {
	if encrypted == "" {
		return nil, nil
	}
	plaintext, err := service.DecryptRealName(encrypted)
	var profile accountInvoiceProfile
	if err != nil || common.UnmarshalJsonStr(plaintext, &profile) != nil {
		return nil, errors.New("could not read the encrypted invoice profile")
	}
	return &profile, nil
}

func GetOwnAccountInvoice(c *gin.Context) {
	id, ok := accountInvoiceID(c)
	if !ok {
		return
	}
	detail, err := model.GetOwnAccountInvoiceDetails(c.Request.Context(), id, c.GetInt("id"))
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	profile, err := readAccountInvoiceProfile(detail.ProfileCipher)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	common.ApiSuccess(c, struct {
		*model.AccountInvoicePublicDetails
		Profile *accountInvoiceProfile `json:"profile,omitempty"`
	}{detail, profile})
}

func ListAccountInvoiceFunding(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		f, ok := invoiceFundingFilter(c, admin)
		if !ok {
			return
		}
		offset, limit, ok := accountInvoicePage(c)
		if !ok {
			return
		}
		items, total, err := model.ListAccountInvoiceFunding(c.Request.Context(), f, offset, limit)
		if err != nil {
			handleAccountInvoiceError(c, err)
			return
		}
		common.ApiSuccess(c, gin.H{"items": items, "total": total})
	}
}

func GetAccountInvoiceFundingDetail(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		f, ok := invoiceFundingFilter(c, admin)
		if !ok {
			return
		}
		id, err := strconv.Atoi(c.Param("topup_id"))
		if err != nil || id <= 0 {
			handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
			return
		}
		detail, err := model.GetAccountInvoiceFundingDetail(c.Request.Context(), f, id, admin)
		if err != nil {
			handleAccountInvoiceError(c, err)
			return
		}
		common.ApiSuccess(c, detail)
	}
}

func invoiceFundingCSV(rows []model.AccountInvoiceFundingRow) ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString("\uFEFF")
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{"用户 ID", "充值记录 ID", "充值订单号", "支付时间（UTC+08:00）", "实付核验状态", "下单金额（元）", "核实实付（元）", "已退款（元）", "开票处理中（元）", "已开票净额（元）", "本单剩余（元）"}); err != nil {
		return nil, err
	}
	money := func(fen int64) string { return fmt.Sprintf("%d.%02d", fen/100, fen%100) }
	for _, row := range rows {
		paid, checkout, status, paidAt := "", "", "待核验", ""
		if row.CheckoutFen > 0 {
			checkout = money(row.CheckoutFen)
		}
		if row.PaidFen != nil {
			paid, status = money(*row.PaidFen), "已核验"
		}
		if row.PaidAt > 0 {
			paidAt = time.Unix(row.PaidAt, 0).In(billexport.Timezone).Format("2006-01-02 15:04:05")
		}
		if err := writer.Write([]string{strconv.Itoa(row.UserID), strconv.Itoa(row.TopUpID), billexport.CSVText(row.TradeNo), paidAt, status, checkout, paid,
			money(row.RefundedFen), money(row.ReservedFen), money(row.IssuedFen), money(row.AvailableFen)}); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	return buffer.Bytes(), writer.Error()
}

func ExportAccountInvoiceFunding(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		filter, ok := invoiceFundingFilter(c, admin)
		if !ok {
			return
		}
		rows, err := model.ExportAccountInvoiceFunding(c.Request.Context(), filter)
		if errors.Is(err, model.ErrAccountInvoiceExportLimit) {
			accountInvoiceFailure(c, http.StatusUnprocessableEntity, "invoice_export_limit", fmt.Sprintf("Export up to %d recharge orders at a time. Narrow the date range and retry.", model.MaxAccountInvoiceFundingExportRows))
			return
		}
		if err != nil {
			handleAccountInvoiceError(c, err)
			return
		}
		data, err := invoiceFundingCSV(rows)
		if err != nil {
			handleAccountInvoiceError(c, err)
			return
		}
		c.Header("Content-Disposition", `attachment; filename="invoice-funding.csv"`)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
	}
}

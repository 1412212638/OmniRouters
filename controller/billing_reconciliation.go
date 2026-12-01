package controller

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func billingHistoryPage(c *gin.Context) (*common.PageInfo, bool) {
	p, err := strconv.Atoi(c.DefaultQuery("p", "1"))
	size, sizeErr := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || sizeErr != nil || p < 1 || size < 1 || size > 100 || p > math.MaxInt/size {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid_page"})
		return nil, false
	}
	return &common.PageInfo{Page: p, PageSize: size}, true
}

func billingScopeFromQuery(c *gin.Context) (model.BillingExport, bool) {
	userID, err := requestedBillingUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid_user"})
		return model.BillingExport{}, false
	}
	return billingExportScope(c, userID)
}

func RegenerateBillingExport(c *gin.Context) {
	scope, ok := billingScopeFromQuery(c)
	if !ok {
		return
	}
	original, err := model.GetBillingExport(c.Request.Context(), c.Param("task_id"))
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && (scope.UserID != original.UserID || scope.OrganizationID != original.OrganizationID)) {
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		common.ApiError(c, err)
		return
	}
	scope.StartMonth, scope.EndMonth, scope.Language = original.StartMonth, original.EndMonth, original.EffectiveLanguage()
	scope.AsOf, scope.Display = original.Cutoff(), original.Display
	enqueueBillingExport(c, scope)
}

func GetBillingExportUsageLogs(c *gin.Context) {
	scope, ok := billingScopeFromQuery(c)
	if !ok {
		return
	}
	page, ok := billingHistoryPage(c)
	if !ok {
		return
	}
	start, startErr := strconv.ParseInt(c.Query("start_timestamp"), 10, 64)
	last, lastErr := strconv.ParseInt(c.Query("end_timestamp"), 10, 64)
	logType, typeErr := strconv.Atoi(c.DefaultQuery("type", "0"))
	// The selected period is at most twelve calendar months, including a leap day.
	validType := logType == model.LogTypeUnknown || logType == model.LogTypeConsume || logType == model.LogTypeRefund
	if startErr != nil || lastErr != nil || start <= 0 || last < start || last == math.MaxInt64 ||
		last-start >= 366*24*60*60 || typeErr != nil || !validType {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid_period"})
		return
	}
	filter := model.BillingUsageLogFilter{
		Start: start, End: last + 1, Type: logType,
		Model: c.Query("model_name"), EmptyModel: c.Query("empty_model") == "true",
		Token: c.Query("token_name"), Group: c.Query("group"),
		RequestID: c.Query("request_id"), UpstreamRequestID: c.Query("upstream_request_id"),
	}
	logs, total, err := model.ListBillingUsageLogs(c.Request.Context(), scope, filter, page.GetStartIdx(), page.PageSize)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	page.SetItems(logs)
	page.SetTotal(int(total))
	common.ApiSuccess(c, page)
}

// Page the three independent breakdowns without truncating any statement totals.
func billingBreakdownPage[T any](rows []T, page, size int) []T {
	start := min(len(rows), (page-1)*size)
	return rows[start : start+min(size, len(rows)-start)]
}

func GetBillingExportOverview(c *gin.Context) {
	scope, ok := billingScopeFromQuery(c)
	if !ok {
		return
	}
	scope.StartMonth, scope.EndMonth = c.Query("start_month"), c.Query("end_month")
	size, err := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if err != nil || size < 1 || size > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid_page"})
		return
	}
	var pages [3]int
	for i, name := range []string{"order_page", "model_page", "day_page"} {
		p, err := strconv.Atoi(c.DefaultQuery(name, "1"))
		if err != nil || p < 1 || p > math.MaxInt/size {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid_page"})
			return
		}
		pages[i] = p
	}
	snapshot := c.Query("snapshot")
	if snapshot != "" || c.Request.URL.Query().Has("as_of") {
		asOf, _ := strconv.ParseInt(c.Query("as_of"), 10, 64)
		if err := service.RestoreBillingPreview(&scope, asOf, snapshot); err != nil {
			billingExportError(c, err)
			return
		}
	} else {
		snapshot, err = service.NewBillingPreview(&scope)
		if err != nil {
			common.ApiError(c, err)
			return
		}
	}
	overview, err := service.GetBillingPreview(c.Request.Context(), scope, snapshot)
	if err != nil {
		billingExportError(c, err)
		return
	}
	result := struct {
		billexport.Overview
		Snapshot   string `json:"snapshot"`
		OrderTotal int    `json:"order_total"`
		ModelTotal int    `json:"model_total"`
		DayTotal   int    `json:"day_total"`
	}{
		Overview: overview, Snapshot: snapshot,
		OrderTotal: len(overview.Orders), ModelTotal: len(overview.Models), DayTotal: len(overview.Days),
	}
	result.Orders = billingBreakdownPage(overview.Orders, pages[0], size)
	result.Models = billingBreakdownPage(overview.Models, pages[1], size)
	result.Days = billingBreakdownPage(overview.Days, pages[2], size)
	common.ApiSuccess(c, result)
}

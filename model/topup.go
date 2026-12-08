package model

import (
	"errors"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type TopUp struct {
	Id                     int     `json:"id"`
	UserId                 int     `json:"user_id" gorm:"index"`
	OrganizationId         int     `json:"organization_id,omitempty" gorm:"index;default:0"`
	OrganizationName       string  `json:"organization_name,omitempty" gorm:"-"`
	Username               string  `json:"username,omitempty" gorm:"-"`
	Amount                 int64   `json:"amount"`
	Money                  float64 `json:"money"`
	TradeNo                string  `json:"trade_no" gorm:"unique;type:varchar(255);index"`
	PaymentMethod          string  `json:"payment_method" gorm:"type:varchar(50)"`
	PaymentProvider        string  `json:"payment_provider" gorm:"type:varchar(50);default:'';index:idx_topup_epay_due,priority:1;index:idx_topup_pancake_due,priority:1"`
	StripeInvoiceID        string  `json:"-" gorm:"type:varchar(255)"`
	InvoiceProfileSnapshot string  `json:"-" gorm:"type:text;column:invoice_profile_snapshot"`
	EpayNextCheckAt        int64   `json:"-" gorm:"not null;default:0;index:idx_topup_epay_due,priority:3"`
	EpayPollReceipt        string  `json:"-" gorm:"type:varchar(255)"`
	PancakeSessionID       string  `json:"-" gorm:"type:varchar(128);index"`
	PancakeStoreID         string  `json:"-" gorm:"type:varchar(128)"`
	PancakeExpiresAt       int64   `json:"-" gorm:"not null;default:0"`
	PancakeNextCheckAt     int64   `json:"-" gorm:"not null;default:0;index:idx_topup_pancake_due,priority:3"`
	PancakeVerifiedExpiry  bool    `json:"-" gorm:"not null;default:false"`
	PaymentUnderReview     bool    `json:"payment_under_review,omitempty" gorm:"-"`
	InvoiceCheckoutFen     int64   `json:"-" gorm:"not null;default:0"`
	InvoiceAvailable       bool    `json:"invoice_available" gorm:"-"`
	CreateTime             int64   `json:"create_time"`
	CompleteTime           int64   `json:"complete_time"`
	Status                 string  `json:"status" gorm:"index:idx_topup_epay_due,priority:2;index:idx_topup_pancake_due,priority:2"`
}

const (
	PaymentMethodStripe       = "stripe"
	PaymentMethodCreem        = "creem"
	PaymentMethodWaffo        = "waffo"
	PaymentMethodWaffoPancake = "waffo_pancake"
	PaymentMethodBalance      = "balance"
)

const (
	PaymentProviderEpay         = "epay"
	PaymentProviderStripe       = "stripe"
	PaymentProviderCreem        = "creem"
	PaymentProviderWaffo        = "waffo"
	PaymentProviderWaffoPancake = "waffo_pancake"
	PaymentProviderBalance      = "balance"
)

var (
	ErrPaymentMethodMismatch    = errors.New("payment method mismatch")
	ErrTopUpNotFound            = errors.New("topup not found")
	ErrTopUpStatusInvalid       = errors.New("topup status invalid")
	ErrInvalidTopUpQuota        = errors.New("invalid top-up quota")
	ErrTopUpQuotaLimitExceeded  = errors.New("top-up quota limit exceeded")
	ErrWalletQuotaLimitExceeded = errors.New("wallet quota limit exceeded")
)

func PaymentProviderFromMethod(paymentMethod string) string {
	switch paymentMethod {
	case PaymentMethodStripe:
		return PaymentProviderStripe
	case PaymentMethodCreem:
		return PaymentProviderCreem
	case PaymentMethodWaffo:
		return PaymentProviderWaffo
	case PaymentMethodWaffoPancake:
		return PaymentProviderWaffoPancake
	default:
		return PaymentProviderEpay
	}
}

func (topUp *TopUp) EffectivePaymentProvider() string {
	if topUp == nil {
		return ""
	}
	if topUp.PaymentProvider != "" {
		return topUp.PaymentProvider
	}
	return PaymentProviderFromMethod(topUp.PaymentMethod)
}

func CalculateTopUpCreditedQuota(topUp *TopUp) int64 {
	if topUp == nil || topUp.Status != common.TopUpStatusSuccess {
		return 0
	}
	switch topUp.EffectivePaymentProvider() {
	case PaymentProviderStripe:
		return decimal.NewFromFloat(topUp.Money).Mul(decimal.NewFromFloat(common.QuotaPerUnit)).IntPart()
	case PaymentProviderCreem:
		return topUp.Amount
	default:
		return decimal.NewFromInt(topUp.Amount).Mul(decimal.NewFromFloat(common.QuotaPerUnit)).IntPart()
	}
}

func (topUp *TopUp) Insert() error {
	var err error
	err = DB.Create(topUp).Error
	return err
}

func topUpQuotaMaxCurrent(creditedQuota int) (int, error) {
	if creditedQuota <= 0 || creditedQuota > common.MaxWalletQuota {
		return 0, ErrInvalidTopUpQuota
	}
	return common.MaxWalletQuota - creditedQuota, nil
}

// ValidateTopUpQuotaCapacity performs the user-facing pre-payment check. The
// settlement path repeats the same invariant with an atomic conditional
// update, because the wallet balance can change after checkout creation.
func ValidateTopUpQuotaCapacity(userId int, creditedQuota int) error {
	maxCurrentQuota, err := topUpQuotaMaxCurrent(creditedQuota)
	if err != nil {
		return err
	}
	var user User
	if err := DB.Select("quota").Where("id = ?", userId).First(&user).Error; err != nil {
		return err
	}
	if user.Quota > maxCurrentQuota {
		return ErrTopUpQuotaLimitExceeded
	}
	return nil
}

// creditTopUpQuota atomically enforces the wallet ceiling while adding quota.
// Keeping the predicate and increment in one UPDATE prevents two
// concurrent callbacks from both passing a separate read/check.
func creditTopUpQuota(tx *gorm.DB, userId int, creditedQuota int, updates map[string]interface{}) error {
	maxCurrentQuota, err := topUpQuotaMaxCurrent(creditedQuota)
	if err != nil {
		return err
	}
	updateFields := make(map[string]interface{}, len(updates)+1)
	for key, value := range updates {
		updateFields[key] = value
	}
	updateFields["quota"] = gorm.Expr("quota + ?", creditedQuota)
	result := tx.Model(&User{}).Where("id = ? AND quota <= ?", userId, maxCurrentQuota).Updates(updateFields)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 1 {
		return nil
	}
	var count int64
	if err := tx.Model(&User{}).Where("id = ?", userId).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	return ErrTopUpQuotaLimitExceeded
}

func (topUp *TopUp) Update() error {
	var err error
	err = DB.Save(topUp).Error
	return err
}

func GetTopUpById(id int) *TopUp {
	var topUp *TopUp
	var err error
	err = DB.Where("id = ?", id).First(&topUp).Error
	if err != nil {
		return nil
	}
	return topUp
}

func GetTopUpByTradeNo(tradeNo string) *TopUp {
	var topUp *TopUp
	var err error
	err = DB.Where("trade_no = ?", tradeNo).First(&topUp).Error
	if err != nil {
		return nil
	}
	return topUp
}

// SetStripeInvoiceID records the invoice created for a paid Stripe Checkout
// session. The ID is kept server-side and is resolved to a fresh PDF URL only
// after the authenticated owner requests it.
func SetStripeInvoiceID(tradeNo string, invoiceID string) error {
	if tradeNo == "" || invoiceID == "" {
		return nil
	}
	return DB.Model(&TopUp{}).Where("trade_no = ? AND payment_provider = ?", tradeNo, PaymentProviderStripe).Update("stripe_invoice_id", invoiceID).Error
}

func markTopUpInvoiceAvailability(topUps []*TopUp) {
	now := common.GetTimestamp()
	for _, topUp := range topUps {
		if topUp != nil && topUp.Status == common.TopUpStatusPending && topUp.EffectivePaymentProvider() == PaymentProviderWaffoPancake {
			expiresAt := topUp.PancakeExpiresAt
			if expiresAt == 0 {
				expiresAt = topUp.CreateTime + PancakeCheckoutLifetimeSeconds
			}
			topUp.PaymentUnderReview = expiresAt <= now
		}
		if topUp == nil || topUp.Status != common.TopUpStatusSuccess {
			continue
		}
		provider := topUp.EffectivePaymentProvider()
		topUp.InvoiceAvailable = provider == PaymentProviderWaffoPancake ||
			provider == PaymentProviderStripe && topUp.StripeInvoiceID != ""
	}
}

func GetUserSuccessfulTopUpQuotaTotal(userId int) (int64, error) {
	var topUps []*TopUp
	err := DB.Model(&TopUp{}).
		Select("user_id, amount, money, payment_method, payment_provider, status").
		Where("user_id = ? AND organization_id = 0 AND status = ?", userId, common.TopUpStatusSuccess).
		Find(&topUps).Error
	if err != nil {
		return 0, err
	}

	var total int64
	for _, topUp := range topUps {
		total += CalculateTopUpCreditedQuota(topUp)
	}
	return total, nil
}

func GetSuccessfulTopUpQuotaTotals() (map[int]int64, error) {
	var topUps []*TopUp
	err := DB.Model(&TopUp{}).
		Select("user_id, amount, money, payment_method, payment_provider, status").
		Where("organization_id = 0 AND status = ?", common.TopUpStatusSuccess).
		Find(&topUps).Error
	if err != nil {
		return nil, err
	}

	totals := make(map[int]int64)
	for _, topUp := range topUps {
		if topUp == nil || topUp.UserId <= 0 {
			continue
		}
		totals[topUp.UserId] += CalculateTopUpCreditedQuota(topUp)
	}
	return totals, nil
}

func UpdatePendingTopUpStatus(tradeNo string, expectedPaymentProvider string, targetStatus string) error {
	if tradeNo == "" {
		return errors.New("未提供支付单号")
	}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		topUp := &TopUp{}
		if err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error; err != nil {
			return ErrTopUpNotFound
		}
		if expectedPaymentProvider != "" && topUp.EffectivePaymentProvider() != expectedPaymentProvider {
			return ErrPaymentMethodMismatch
		}
		if topUp.Status != common.TopUpStatusPending {
			return ErrTopUpStatusInvalid
		}

		topUp.Status = targetStatus
		return tx.Save(topUp).Error
	})
}

// RechargeEpay 原子完成易支付订单：订单行锁、状态校验、成功更新与用户额度增加
// 在同一个事务内完成，因此同一订单的并发/重复回调（包括多实例部署下）最多充值一次。
// alreadyDone=true 表示订单此前已完成，本次为幂等重复回调。
// 进程内的 LockOrder 只是优化，正确性由本函数的数据库行锁保证。
func RechargeEpay(tradeNo string, actualPaymentMethod string, callerIp string) (alreadyDone bool, err error) {
	_, alreadyDone, err = rechargeEpay(tradeNo, actualPaymentMethod, callerIp, nil)
	return alreadyDone, err
}

// RechargeEpayFromCallback settles the wallet before storing verified payment evidence.
// Settlement errors and retryable evidence errors are returned separately so a
// callback can request a retry after its wallet transaction has committed.
func RechargeEpayFromCallback(tradeNo, actualPaymentMethod, callerIp string, paidFen int64, providerTradeNo string) (alreadyDone bool, evidenceErr, settlementErr error) {
	topUp, alreadyDone, err := rechargeEpay(tradeNo, actualPaymentMethod, callerIp, &EpayConfirmation{PaidFen: paidFen, Receipt: providerTradeNo})
	if err != nil {
		return false, nil, err
	}
	return alreadyDone, recordEpayInvoiceFunding(topUp, paidFen, strings.TrimSpace(providerTradeNo)), nil
}

func rechargeEpay(tradeNo, actualPaymentMethod, callerIp string, confirmation *EpayConfirmation) (topUp *TopUp, alreadyDone bool, err error) {
	if tradeNo == "" {
		return nil, false, errors.New("未提供支付单号")
	}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	var quotaToAdd int
	topUp = &TopUp{}
	err = DB.Transaction(func(tx *gorm.DB) error {
		if err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error; err != nil {
			return ErrTopUpNotFound
		}
		if topUp.PaymentProvider != PaymentProviderEpay {
			return ErrPaymentMethodMismatch
		}
		queryEvidence := confirmation != nil && confirmation.FromQuery && confirmation.SaveEvidence && topUp.InvoiceCheckoutFen > 0 && topUp.OrganizationId == 0
		// A callback may settle while the poll is waiting on the gateway. A
		// matching query can still supply the missing invoice receipt.
		if topUp.Status == common.TopUpStatusSuccess {
			alreadyDone = true
			if queryEvidence && topUp.EpayPollReceipt == "" && confirmation.PaidFen == topUp.InvoiceCheckoutFen && accountInvoiceReferenceValid(confirmation.Receipt, 255) {
				return tx.Model(topUp).Updates(map[string]any{"epay_poll_receipt": confirmation.Receipt, "epay_next_check_at": common.GetTimestamp() + 60}).Error
			}
			return nil
		}
		locallyExpired := topUp.Status == common.TopUpStatusExpired && topUp.EpayNextCheckAt != 0
		if topUp.Status != common.TopUpStatusPending && !locallyExpired {
			return ErrTopUpStatusInvalid
		}
		if locallyExpired || (confirmation != nil && confirmation.FromQuery) {
			if confirmation == nil || !accountInvoiceReferenceValid(confirmation.Receipt, 255) || confirmation.PaidFen <= 0 || confirmation.PaidFen != EpayCheckoutFen(topUp) {
				return ErrTopUpStatusInvalid
			}
		}
		topUp.EpayNextCheckAt = 0
		if queryEvidence {
			topUp.EpayPollReceipt = confirmation.Receipt
			topUp.EpayNextCheckAt = common.GetTimestamp() + 60
		}
		if actualPaymentMethod != "" && topUp.PaymentMethod != actualPaymentMethod {
			topUp.PaymentMethod = actualPaymentMethod
		}
		var quotaErr error
		quotaToAdd, quotaErr = common.WalletQuotaFromDecimalStrict(
			decimal.NewFromInt(topUp.Amount).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
		)
		if quotaErr != nil || quotaToAdd <= 0 {
			return ErrInvalidTopUpQuota
		}
		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}
		if err := creditTopUpWallet(tx, topUp, quotaToAdd, nil); err != nil {
			return err
		}
		return ApplyFirstTopUpReferralCashbackTx(tx, topUp, quotaToAdd)
	})
	if err != nil {
		if !errors.Is(err, ErrTopUpNotFound) && !errors.Is(err, ErrPaymentMethodMismatch) && !errors.Is(err, ErrTopUpStatusInvalid) {
			common.SysError("epay topup failed: " + err.Error())
		}
		return nil, false, err
	}
	if alreadyDone {
		return topUp, true, nil
	}
	syncTopUpWalletCache(topUp, quotaToAdd, "epay topup")

	common.SysLog(fmt.Sprintf("易支付充值成功 trade_no=%s user_id=%d quota_to_add=%d money=%.2f", topUp.TradeNo, topUp.UserId, quotaToAdd, topUp.Money))
	RecordTopupLog(topUp.UserId, fmt.Sprintf("使用在线充值成功，充值金额: %v，支付金额：%f", logger.LogQuota(quotaToAdd), topUp.Money), callerIp, topUp.PaymentMethod, PaymentProviderEpay, topUp.OrganizationId)
	return topUp, false, nil
}

func recordEpayInvoiceFunding(topUp *TopUp, paidFen int64, providerTradeNo string) error {
	if topUp.OrganizationId != 0 || topUp.InvoiceCheckoutFen <= 0 {
		return nil
	}
	if paidFen != topUp.InvoiceCheckoutFen || providerTradeNo == "" {
		common.SysLog(fmt.Sprintf("易支付实付待人工核验 trade_no=%s: 回调缺少有效的交易号或实付金额不匹配", topUp.TradeNo))
		return nil
	}
	err := accountInvoiceDBError(DB.Transaction(func(tx *gorm.DB) error {
		return RecordEpayAccountInvoiceFundingTx(tx, topUp, paidFen, providerTradeNo)
	}))
	if errors.Is(err, ErrAccountInvoiceInvalid) || errors.Is(err, ErrAccountInvoiceConflict) {
		common.SysError(fmt.Sprintf("易支付实付待人工核验 trade_no=%s: %v", topUp.TradeNo, err))
		return nil
	}
	return err
}

func Recharge(referenceId string, customerId string, callerIp string) (err error) {
	if referenceId == "" {
		return errors.New("未提供支付单号")
	}

	var quota int
	topUp := &TopUp{}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	err = DB.Transaction(func(tx *gorm.DB) error {
		err := lockForUpdate(tx).Where(refCol+" = ?", referenceId).First(topUp).Error
		if err != nil {
			return errors.New("充值订单不存在")
		}

		if topUp.EffectivePaymentProvider() != PaymentProviderStripe {
			return ErrPaymentMethodMismatch
		}

		if topUp.Status != common.TopUpStatusPending {
			return errors.New("充值订单状态错误")
		}

		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		err = tx.Save(topUp).Error
		if err != nil {
			return err
		}

		quota, err = common.WalletQuotaFromDecimalStrict(
			decimal.NewFromFloat(topUp.Money).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
		)
		if err != nil || quota <= 0 {
			return ErrInvalidTopUpQuota
		}
		if err := creditTopUpWallet(tx, topUp, quota, map[string]interface{}{"stripe_customer": customerId}); err != nil {
			return err
		}
		return ApplyFirstTopUpReferralCashbackTx(tx, topUp, quota)
	})

	if err != nil {
		common.SysError("topup failed: " + err.Error())
		return errors.New("充值失败，请稍后重试")
	}
	syncTopUpWalletCache(topUp, quota, "stripe topup")

	RecordTopupLog(topUp.UserId, fmt.Sprintf("使用在线充值成功，充值金额: %v，支付金额：%d", logger.FormatQuota(quota), topUp.Amount), callerIp, topUp.PaymentMethod, PaymentMethodStripe, topUp.OrganizationId)

	return nil
}

func attachTopUpUsernames(topups []*TopUp) error {
	if len(topups) == 0 {
		return nil
	}

	organizationIDs := make([]int, 0)
	userIDs := make([]int, 0, len(topups))
	userIDSet := make(map[int]struct{}, len(topups))
	for _, topUp := range topups {
		if topUp == nil || topUp.UserId <= 0 {
			continue
		}
		if topUp.OrganizationId > 0 {
			organizationIDs = append(organizationIDs, topUp.OrganizationId)
		}
		if _, exists := userIDSet[topUp.UserId]; exists {
			continue
		}
		userIDSet[topUp.UserId] = struct{}{}
		userIDs = append(userIDs, topUp.UserId)
	}
	if len(userIDs) == 0 {
		return nil
	}

	type topUpUserBrief struct {
		Id       int
		Username string
	}

	var users []topUpUserBrief
	if err := DB.Model(&User{}).Select("id, username").Where("id IN ?", userIDs).Find(&users).Error; err != nil {
		return err
	}

	names, err := OrganizationNames(organizationIDs)
	if err != nil {
		return err
	}
	usernamesByID := make(map[int]string, len(users))
	for _, user := range users {
		usernamesByID[user.Id] = user.Username
	}

	for _, topUp := range topups {
		if topUp == nil {
			continue
		}
		topUp.OrganizationName = names[topUp.OrganizationId]
		topUp.Username = usernamesByID[topUp.UserId]
	}
	markTopUpInvoiceAvailability(topups)
	return nil
}

func payerTopUpHistoryQuery(tx *gorm.DB, userId int) *gorm.DB {
	return tx.Model(&TopUp{}).Where("user_id = ?", userId)
}

func GetUserTopUps(userId int, pageInfo *common.PageInfo) (topups []*TopUp, total int64, err error) {
	// Start transaction
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := payerTopUpHistoryQuery(tx, userId)

	// Get total count within transaction
	err = query.Count(&total).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	// Get paginated topups within same transaction
	err = query.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&topups).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	// Commit transaction
	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	if err = attachTopUpUsernames(topups); err != nil {
		return nil, 0, err
	}

	return topups, total, nil
}

type AdminTopUpFilter struct {
	TradeNo  string
	Username string
	UserID   int
}

// GetAllTopUps lists personal and organization orders across the full admin history.
func GetAllTopUps(filter AdminTopUpFilter, pageInfo *common.PageInfo) (topups []*TopUp, total int64, err error) {
	tradePattern, err := sanitizeLikePattern(filter.TradeNo)
	if err != nil {
		return nil, 0, err
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&TopUp{})
		if tradePattern != "" {
			query = query.Where("trade_no LIKE ? ESCAPE '!'", tradePattern)
		}
		if filter.UserID != 0 {
			query = query.Where("user_id = ?", filter.UserID)
		}
		if username := strings.TrimSpace(filter.Username); username != "" {
			literal := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(username)
			userIDs := tx.Model(&User{}).Select("id").
				Where("LOWER(username) LIKE LOWER(?) ESCAPE '!'", "%"+literal+"%")
			query = query.Where("user_id IN (?)", userIDs)
		}
		if err := query.Count(&total).Error; err != nil {
			return err
		}
		return query.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&topups).Error
	})
	if err != nil {
		common.SysError("failed to list admin topups: " + err.Error())
		return nil, 0, errors.New("搜索充值记录失败")
	}
	if err = attachTopUpUsernames(topups); err != nil {
		return nil, 0, err
	}
	return topups, total, nil
}

// searchTopUpCountHardLimit 搜索充值记录时 COUNT 的安全上限，
// 防止对超大表执行无界 COUNT 触发 DoS。
const searchTopUpCountHardLimit = 10000

// SearchUserTopUps 按订单号搜索某用户的充值记录
func SearchUserTopUps(userId int, keyword string, pageInfo *common.PageInfo) (topups []*TopUp, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := payerTopUpHistoryQuery(tx, userId)
	if keyword != "" {
		pattern, perr := sanitizeLikePattern(keyword)
		if perr != nil {
			tx.Rollback()
			return nil, 0, perr
		}
		query = query.Where("trade_no LIKE ? ESCAPE '!'", pattern)
	}

	if err = query.Limit(searchTopUpCountHardLimit).Count(&total).Error; err != nil {
		tx.Rollback()
		common.SysError("failed to count search topups: " + err.Error())
		return nil, 0, errors.New("搜索充值记录失败")
	}

	if err = query.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&topups).Error; err != nil {
		tx.Rollback()
		common.SysError("failed to search topups: " + err.Error())
		return nil, 0, errors.New("搜索充值记录失败")
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	if err = attachTopUpUsernames(topups); err != nil {
		return nil, 0, err
	}
	return topups, total, nil
}

// ManualCompleteTopUp 管理员手动完成订单并给用户充值
func ManualCompleteTopUp(tradeNo string, callerIp string) error {
	if tradeNo == "" {
		return errors.New("未提供订单号")
	}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	var userId int
	var organizationId int
	var quotaToAdd int
	var quotaErr error
	var payMoney float64
	var paymentMethod string
	var alreadyDone bool

	err := DB.Transaction(func(tx *gorm.DB) error {
		topUp := &TopUp{}
		// 行级锁，避免并发补单
		if err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error; err != nil {
			return errors.New("充值订单不存在")
		}

		// 幂等处理：已成功直接返回
		if topUp.Status == common.TopUpStatusSuccess {
			alreadyDone = true
			return nil
		}

		if topUp.Status != common.TopUpStatusPending {
			return errors.New("订单状态不是待支付，无法补单")
		}

		// 计算应充值额度：
		// - Stripe 订单：Money 代表经分组倍率换算后的美元数量，直接 * QuotaPerUnit
		// - Creem 的 Amount 已经是额度，不再乘 QuotaPerUnit
		// - 其他订单（如易支付）：Amount 为美元数量，* QuotaPerUnit
		switch topUp.EffectivePaymentProvider() {
		case PaymentProviderStripe:
			quotaToAdd, quotaErr = common.WalletQuotaFromDecimalStrict(
				decimal.NewFromFloat(topUp.Money).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
			)
		case PaymentProviderCreem:
			quotaToAdd, quotaErr = common.WalletQuotaFromDecimalStrict(decimal.NewFromInt(topUp.Amount))
		default:
			quotaToAdd, quotaErr = common.WalletQuotaFromDecimalStrict(
				decimal.NewFromInt(topUp.Amount).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
			)
		}
		if quotaErr != nil || quotaToAdd <= 0 {
			return ErrInvalidTopUpQuota
		}

		// 标记完成
		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}

		// 增加用户额度（立即写库，保持一致性）
		if err := creditTopUpWallet(tx, topUp, quotaToAdd, nil); err != nil {
			return err
		}
		if err := ApplyFirstTopUpReferralCashbackTx(tx, topUp, quotaToAdd); err != nil {
			return err
		}

		userId = topUp.UserId
		organizationId = topUp.OrganizationId
		payMoney = topUp.Money
		paymentMethod = topUp.PaymentMethod
		return nil
	})

	if err != nil {
		return err
	}
	if alreadyDone {
		return nil
	}

	// 事务外记录日志，避免阻塞
	syncTopUpWalletCache(&TopUp{UserId: userId, OrganizationId: organizationId}, quotaToAdd, "manual topup")
	RecordTopupLog(userId, fmt.Sprintf("管理员补单成功，充值金额: %v，支付金额：%f", logger.FormatQuota(quotaToAdd), payMoney), callerIp, paymentMethod, "admin", organizationId)
	return nil
}
func RechargeCreem(referenceId string, customerEmail string, customerName string, callerIp string) (err error) {
	if referenceId == "" {
		return errors.New("未提供支付单号")
	}

	var quota int
	topUp := &TopUp{}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	err = DB.Transaction(func(tx *gorm.DB) error {
		err := lockForUpdate(tx).Where(refCol+" = ?", referenceId).First(topUp).Error
		if err != nil {
			return errors.New("充值订单不存在")
		}

		if topUp.EffectivePaymentProvider() != PaymentProviderCreem {
			return ErrPaymentMethodMismatch
		}

		if topUp.Status != common.TopUpStatusPending {
			return errors.New("充值订单状态错误")
		}

		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		err = tx.Save(topUp).Error
		if err != nil {
			return err
		}

		// Creem 直接使用 Amount 作为充值额度（整数）
		quota, err = common.WalletQuotaFromDecimalStrict(decimal.NewFromInt(topUp.Amount))
		if err != nil || quota <= 0 {
			return ErrInvalidTopUpQuota
		}

		// 构建更新字段，优先使用邮箱，如果邮箱为空则使用用户名
		updateFields := map[string]interface{}{}

		// 如果有客户邮箱，尝试更新用户邮箱（仅当用户邮箱为空时）
		if customerEmail != "" {
			// 先检查用户当前邮箱是否为空
			var user User
			err = tx.Where("id = ?", topUp.UserId).First(&user).Error
			if err != nil {
				return err
			}

			// 如果用户邮箱为空，则更新为支付时使用的邮箱
			if user.Email == "" {
				updateFields["email"] = customerEmail
			}
		}

		if err := creditTopUpWallet(tx, topUp, quota, updateFields); err != nil {
			return err
		}
		return ApplyFirstTopUpReferralCashbackTx(tx, topUp, quota)
	})

	if err != nil {
		common.SysError("creem topup failed: " + err.Error())
		return errors.New("充值失败，请稍后重试")
	}
	syncTopUpWalletCache(topUp, quota, "creem topup")

	RecordTopupLog(topUp.UserId, fmt.Sprintf("使用Creem充值成功，充值额度: %v，支付金额：%.2f", quota, topUp.Money), callerIp, topUp.PaymentMethod, PaymentMethodCreem, topUp.OrganizationId)

	return nil
}

func RechargeWaffo(tradeNo string, callerIp string) (err error) {
	if tradeNo == "" {
		return errors.New("未提供支付单号")
	}

	var quotaToAdd int
	topUp := &TopUp{}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	err = DB.Transaction(func(tx *gorm.DB) error {
		err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error
		if err != nil {
			return errors.New("充值订单不存在")
		}

		if topUp.EffectivePaymentProvider() != PaymentProviderWaffo {
			return ErrPaymentMethodMismatch
		}

		if topUp.Status == common.TopUpStatusSuccess {
			return nil // 幂等：已成功直接返回
		}

		if topUp.Status != common.TopUpStatusPending {
			return errors.New("充值订单状态错误")
		}

		quotaToAdd, err = common.WalletQuotaFromDecimalStrict(
			decimal.NewFromInt(topUp.Amount).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
		)
		if err != nil || quotaToAdd <= 0 {
			return ErrInvalidTopUpQuota
		}

		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}

		if err := creditTopUpWallet(tx, topUp, quotaToAdd, nil); err != nil {
			return err
		}
		return ApplyFirstTopUpReferralCashbackTx(tx, topUp, quotaToAdd)
	})

	if err != nil {
		common.SysError("waffo topup failed: " + err.Error())
		return errors.New("充值失败，请稍后重试")
	}
	syncTopUpWalletCache(topUp, quotaToAdd, "waffo topup")

	if quotaToAdd > 0 {
		RecordTopupLog(topUp.UserId, fmt.Sprintf("Waffo充值成功，充值额度: %v，支付金额: %.2f", logger.FormatQuota(quotaToAdd), topUp.Money), callerIp, topUp.PaymentMethod, PaymentMethodWaffo, topUp.OrganizationId)
	}

	return nil
}

// RechargeWaffoPancake preserves the original single-argument API for callers
// that do not have a webhook client IP. Webhook handlers should use
// RechargeWaffoPancakeWithResult so the top-up audit record includes it and
// duplicate callbacks can be identified without sending duplicate notices.
func RechargeWaffoPancake(tradeNo string) error {
	_, err := RechargeWaffoPancakeWithResult(tradeNo, "")
	return err
}

// RechargeWaffoPancakeWithResult atomically credits a Waffo Pancake order.
// alreadyDone is true when the order was already completed, allowing callers
// to keep webhook notifications idempotent across retries and instances.
func RechargeWaffoPancakeWithResult(tradeNo string, callerIp string) (alreadyDone bool, err error) {
	if tradeNo == "" {
		return false, errors.New("未提供支付单号")
	}

	var quotaToAdd int
	topUp := &TopUp{}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	err = DB.Transaction(func(tx *gorm.DB) error {
		err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error
		if err != nil {
			return errors.New("充值订单不存在")
		}

		if topUp.EffectivePaymentProvider() != PaymentProviderWaffoPancake {
			return ErrPaymentMethodMismatch
		}

		if topUp.Status == common.TopUpStatusSuccess {
			alreadyDone = true
			return nil
		}

		if topUp.Status != common.TopUpStatusPending && !(topUp.Status == common.TopUpStatusExpired && topUp.PancakeVerifiedExpiry) {
			return errors.New("充值订单状态错误")
		}

		quotaToAdd, err = common.WalletQuotaFromDecimalStrict(
			decimal.NewFromInt(topUp.Amount).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
		)
		if err != nil || quotaToAdd <= 0 {
			return ErrInvalidTopUpQuota
		}

		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}

		if err := creditTopUpWallet(tx, topUp, quotaToAdd, nil); err != nil {
			return err
		}
		return ApplyFirstTopUpReferralCashbackTx(tx, topUp, quotaToAdd)
	})

	if err != nil {
		common.SysError("waffo pancake topup failed: " + err.Error())
		return false, errors.New("充值失败，请稍后重试")
	}
	if alreadyDone {
		return true, nil
	}
	syncTopUpWalletCache(topUp, quotaToAdd, "waffo pancake topup")

	if quotaToAdd > 0 {
		RecordTopupLog(topUp.UserId, fmt.Sprintf("Waffo Pancake充值成功，充值额度: %v，支付金额: %.2f", logger.FormatQuota(quotaToAdd), topUp.Money), callerIp, topUp.PaymentMethod, PaymentProviderWaffoPancake, topUp.OrganizationId)
	}

	return false, nil
}

package model

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type C2cOrder struct {
	ID             int64           `json:"id" gorm:"column:id"`
	AdsID          int64           `json:"ads_id" gorm:"column:ads_id"`
	OrderID        string          `json:"order_id" gorm:"column:order_id"`
	BuyerID        int64           `json:"buyer_id" gorm:"column:buyer_id"`
	SellerID       int64           `json:"seller_id" gorm:"column:seller_id"`
	Currency       string          `json:"currency" gorm:"column:currency"`               // 虚拟币
	CurrencyFiat   string          `json:"currency_fiat" gorm:"column:currency_fiat"`     // 法币
	Price          decimal.Decimal `json:"price" gorm:"column:price"`                     // 成交单价
	Total          decimal.Decimal `json:"total" gorm:"column:total"`                     // 成交总数
	TotalPrice     decimal.Decimal `json:"total_price" gorm:"column:total_price"`         // 成交总价
	PayMethod      string          `json:"pay_method" gorm:"column:pay_method"`           // 支付方式
	Status         int8            `json:"status" gorm:"column:status"`                   // 0未处理  1已处理 2法币支付 3虚拟币放行 4已取消 5申诉
	PayTime        int64           `json:"pay_time" gorm:"column:pay_time"`               // 买家支付时间
	PayTimeout     int64           `json:"pay_timeout" gorm:"column:pay_timeout"`         // 买家支付截止时间
	PayCertificate string          `json:"pay_certificate" gorm:"column:pay_certificate"` // 支付凭证
	ConfirmTime    int64           `json:"confirm_time" gorm:"column:confirm_time"`       // 卖家确认时间
	ConfirmTimeout int64           `json:"confirm_timeout" gorm:"column:confirm_timeout"` // 卖家确认截止时间
	FinishTime     int64           `json:"finish_time" gorm:"column:finish_time"`         // 订单完成时间
	CancelTime     int64           `json:"cancel_time" gorm:"column:cancel_time"`
	CancelReason   string          `json:"cancel_reason" gorm:"column:cancel_reason"`
	AppealTime     int64           `json:"appeal_time" gorm:"column:appeal_time"`     // 申诉时间
	AppealReason   string          `json:"appeal_reason" gorm:"column:appeal_reason"` // 申诉理由
	AppealResult   string          `json:"appeal_result" gorm:"column:appeal_result"` // 申诉结果
	CreatedAt      time.Time       `json:"created_at" gorm:"column:created_at"`
	UpdatedAt      time.Time       `json:"updated_at" gorm:"column:updated_at"`
}

func (m *C2cOrder) TableName() string {
	return "c2c_order"
}

func (m *C2cOrder) Create(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Create(m).Error
}

func (m *C2cOrder) GetByID(ctx context.Context, db *gorm.DB, id int64) error {
	return db.WithContext(ctx).Where("`id` = ?", id).Take(m).Error
}

func (m *C2cOrder) List(ctx context.Context, db *gorm.DB, list []*C2cAds, where map[string]any) error {
	return QueryList(ctx, m, db, list, where)
}

func (m *C2cOrder) ListWithPage(ctx context.Context, db *gorm.DB, list any, where map[string]any) (int64, error) {
	return QueryListWithTotal(ctx, m, db, list, where)
}

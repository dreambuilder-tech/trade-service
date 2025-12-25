package model

import (
	"context"
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// C2cAds  c2c ads
type C2cAds struct {
	ID           int64           `json:"id" gorm:"column:id"`
	MemberID     int64           `json:"member_id" gorm:"column:member_id"`
	Side         int             `json:"side" gorm:"column:side"`                   // 挂单方向 1买单 2卖单
	Currency     string          `json:"currency" gorm:"column:currency"`           // 虚拟币
	CurrencyFiat string          `json:"currency_fiat" gorm:"column:currency_fiat"` // 法币
	Price        decimal.Decimal `json:"price" gorm:"column:price"`                 // 币单价
	Total        decimal.Decimal `json:"total" gorm:"column:total"`                 // 币总数
	Remain       decimal.Decimal `json:"remain" gorm:"column:remain"`               // 币剩余数
	Frozen       decimal.Decimal `json:"frozen" gorm:"column:frozen"`               // 币冻结数
	MinCount     decimal.Decimal `json:"min_count" gorm:"column:min_count"`         // 最小交易数量
	MaxCount     decimal.Decimal `json:"max_count" gorm:"column:max_count"`         // 最大交易数量
	Status       int             `json:"status" gorm:"column:status"`               // 1上架 2下架 3已完成 4异常
	PayMethods   json.RawMessage `json:"pay_methods" gorm:"column:pay_methods"`     // 可支付方式
	CreatedAt    time.Time       `json:"created_at" gorm:"column:created_at"`
	UpdatedAt    time.Time       `json:"updated_at" gorm:"column:updated_at"`
}

func (m *C2cAds) TableName() string {
	return "c2c_ads"
}

func (m *C2cAds) Create(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Create(m).Error
}

func (m *C2cAds) GetByID(ctx context.Context, db *gorm.DB, id int64) error {
	return db.WithContext(ctx).Where("`id` = ?", id).Take(m).Error
}

func (m *C2cAds) List(ctx context.Context, db *gorm.DB, list []*C2cAds, where map[string]any) error {
	return QueryList(ctx, m, db, list, where)
}

func (m *C2cAds) ListWithPage(ctx context.Context, db *gorm.DB, list any, where map[string]any) (int64, error) {
	return QueryListWithTotal(ctx, m, db, list, where)
}

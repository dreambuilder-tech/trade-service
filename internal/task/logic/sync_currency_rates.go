package logic

import (
	"context"
	"wallet/common-lib/consts/currency"
	"wallet/common-lib/consts/rds_keys"
	"wallet/common-lib/rdb"
	"wallet/common-lib/utils"
	"wallet/common-lib/utils/restyx/ouyi"
	"wallet/common-lib/zapx"
)

func SyncCurrencyRates() {
	ouYiClient := ouyi.GetClient()
	if ouYiClient == nil {
		ouYiClient = ouyi.InitOuYiClient()
	}

	req := ouyi.C2CTradingOrdersReq{
		QuoteCurrency: currency.CNY,
		BaseCurrency:  currency.USDT,
		Limit:         20,
	}

	resp, err := ouYiClient.C2CTradingOrders(context.Background(), &req)
	if err != nil {
		zapx.ErrorfCtx(context.Background(), "C2CTradingOrders err:%v", err)
		return
	}

	err = rdb.Client.Set(context.Background(), rds_keys.C2COuYiOrders(req.QuoteCurrency, req.BaseCurrency), utils.ToJson(resp), 0).Err()
	if err != nil {
		zapx.ErrorfCtx(context.Background(), "SyncCurrencyRates err:%v", err)
		return
	}
}

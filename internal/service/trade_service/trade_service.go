package trade_service

import (
	"context"
	"encoding/json"
	"fmt"
	"trade-service/internal/model"
	"wallet/common-lib/consts/rds_keys"
	"wallet/common-lib/dbs"
	"wallet/common-lib/rdb"
	"wallet/common-lib/rpcx/contracts"
	"wallet/common-lib/zapx"

	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

func C2CPrice(ctx context.Context, req *contracts.C2CPriceReq) (*contracts.C2CPriceResp, error) {
	price, err := rdb.Client.Get(ctx, rds_keys.C2COuYiPrice(req.From, req.To)).Result()
	if err != nil {
		zapx.ErrorfCtx(ctx, "C2CPrice Get err:%v", err.Error())
		return nil, err
	}

	resp := new(contracts.C2CPriceResp)
	err = json.Unmarshal([]byte(price), resp)
	if err != nil {
		zapx.ErrorfCtx(ctx, "C2CPrice Unmarshal err:%v", err.Error())
		return nil, err
	}

	return resp, nil
}

func C2CList(ctx context.Context, req *contracts.C2CListReq) (*contracts.C2CListResp, error) {
	resp := new(contracts.C2CListResp)
	zs, err := rdb.Client.ZRevRangeByScoreWithScores(ctx, rds_keys.C2CQueue(req.Side, req.Currency, req.CurrencyFait), &redis.ZRangeBy{
		Min:    fmt.Sprintf("(%v", req.Offset),
		Max:    "+inf",
		Offset: 0,
		Count:  req.Limit,
	}).Result()
	if err != nil {
		zapx.ErrorfCtx(ctx, "C2CList err:%v", err.Error())
		return nil, err
	}

	adsID := make([]int, 0)
	order := "FIELD(id,"
	for index, z := range zs {
		adID, ok := z.Member.(int)
		if !ok {
			continue
		}
		order += fmt.Sprintf("%v", z.Member)
		if index < len(zs)-1 {
			order += ","
		} else {
			order += ")"
		}
		resp.LatestOffset = decimal.NewFromFloat(z.Score)
		adsID = append(adsID, adID)
	}
	resp.Limit = len(zs)

	//获取adsID对应的数据
	md := new(model.C2cAds)
	total := int64(0)
	list := make([]contracts.C2CList, 0)
	total, err = md.ListWithPage(ctx, dbs.Trade, list, map[string]any{
		"side":   req.Side,
		"_order": order,
		"_in": map[string]any{
			"id": adsID,
		},
	})
	if err != nil {
		zapx.ErrorfCtx(ctx, "C2CList err:%v", err.Error())
		return nil, err
	}

	resp.Total = total
	resp.List = list
	return resp, nil
}

func C2COrderHistory(ctx context.Context, req *contracts.C2COrderHistoryReq) (*contracts.C2COrderHistoryResp, error) {
	trade := new(model.C2cOrder)
	var list []*contracts.C2COrderHistoryData
	where := map[string]any{}
	where["_offset"] = (req.Page - 1) * req.Size
	where["_limit"] = req.Size

	total, err := trade.ListWithPage(ctx, dbs.Trade, &list, where)
	if err != nil {
		return nil, err
	}
	return &contracts.C2COrderHistoryResp{
		Total: total,
		List:  list,
	}, nil
}

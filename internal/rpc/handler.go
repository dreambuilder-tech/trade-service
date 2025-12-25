package rpc

import (
	"context"
	"trade-service/internal/service/trade_service"
	"wallet/common-lib/rpcx/contracts"
)

type Handler struct {
}

func (*Handler) C2CPrice(ctx context.Context, req *contracts.C2CPriceReq, resp *contracts.C2CPriceResp) error {
	r, err := trade_service.C2CPrice(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) C2CList(ctx context.Context, req *contracts.C2CListReq, resp *contracts.C2CListResp) error {
	r, err := trade_service.C2CList(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) C2COrderHistory(ctx context.Context, req *contracts.C2COrderHistoryReq, resp *contracts.C2COrderHistoryResp) error {
	r, err := trade_service.C2COrderHistory(ctx, req)
	if r != nil {
		*resp = *r
	}
	return err
}

func (*Handler) C2CBuy(ctx context.Context, req *contracts.C2CBuyReq, resp *contracts.C2CBuyResp) error {
	return nil
}

func (*Handler) C2CSell(ctx context.Context, req *contracts.C2CSellReq, resp *contracts.C2CSellResp) error {
	return nil
}

func (*Handler) OrderParticipants(ctx context.Context, req *contracts.OrderParticipantsReq, resp *contracts.OrderParticipantsResp) error {
	return nil
}

package logic

import (
	"context"
	"zgsi/ks/shop/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddOrderLogic {
	return &AddOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddOrderLogic) AddOrder(req *types.AddOrderRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	goodList := []*user.GoodsLists{}

	for _, g := range req.GoodList {
		goodList = append(goodList, &user.GoodsLists{
			ProductId: g.ProductId,
			Quantity:  g.Quantity,
		})
	}
	data, err := l.svcCtx.UserRpc.AddOrder(l.ctx, &user.AddOrderReq{
		UserId:    req.UserId,
		GoodsList: goodList,
	})
	if err != nil {
		return &types.Response{
			Code: 400,
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}
	return &types.Response{
		Code: 200,
		Msg:  "success",
		Data: data,
	}, nil
}

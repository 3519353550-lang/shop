package logic

import (
	"context"
	"zgsi/ks/shop/user/pkg"

	"zgsi/ks/shop/user/internal/svc"
	"zgsi/ks/shop/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddShopLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddShopLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddShopLogic {
	return &AddShopLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddShopLogic) AddShop(in *user.AddShopReq) (*user.AddShopResp, error) {
	// todo: add your logic here and delete this line
	pkg.AddStock(in.ProductId, int(in.Sock))
	return &user.AddShopResp{
		Success: true,
	}, nil
}

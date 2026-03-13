package logic

import (
	"context"
	"errors"
	"zgsi/ks/shop/user/configs"
	"zgsi/ks/shop/user/model"
	"zgsi/ks/shop/user/pkg"

	"zgsi/ks/shop/user/internal/svc"
	"zgsi/ks/shop/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddOrderLogic {
	return &AddOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddOrderLogic) AddOrder(in *user.AddOrderReq) (*user.AddOrderResp, error) {
	// todo: add your logic here and delete this line

	goodsList := in.GoodsList

	ids := make([]int64, 0)

	totalAmount := 0.0
	sn := pkg.OrderSn()
	for _, lists := range goodsList {
		ids = append(ids, lists.ProductId)
	}

	var Product model.Product
	list, err := Product.FindProductById(configs.DB, ids)
	if err != nil {
		return nil, err
	}

	if list == nil {
		return nil, errors.New("商品不存在")
	}
	for _, id := range ids {
		for _, lists := range goodsList {
			pkg.DelStock(id, int(lists.Quantity))
		}

	}
	for _, id := range ids {
		pkg.GetStock(id)
	}

	var orderItem []model.OrderItem
	for _, product := range list {
		for _, lists := range goodsList {

			orderItem = append(orderItem, model.OrderItem{
				//Model:        gorm.Model{},
				OrderId:      0,
				ProductId:    int64(product.ID),
				ProductPrice: product.Price,
				Amount:       float64(lists.Quantity) * product.Price,
				Quantity:     lists.Quantity,
			})
			totalAmount += float64(lists.Quantity) * product.Price
		}

	}

	order := model.Order{
		//Model:       gorm.Model{},
		UserId:      in.UserId,
		OrderSn:     sn,
		TotalAmount: totalAmount,
		Status:      0,
	}

	if err = order.AddOrder(configs.DB); err != nil {
		return nil, errors.New("订单表填充失败")
	}
	for i, _ := range orderItem {
		orderItem[i].OrderId = int64(order.ID)
	}
	if err = order.AddOrderItem(configs.DB, orderItem); err != nil {
		return nil, errors.New("订单表详细填充失败")
	}
	//pay := pkg.AliPay(sn, totalAmount)

	return &user.AddOrderResp{
		PayUrl:      "",
		TotalAmount: float32(totalAmount),
		OrderSn:     sn,
	}, nil
}

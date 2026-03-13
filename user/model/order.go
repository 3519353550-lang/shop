package model

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	UserId      int64   `gorm:"type:int(11);not null;comment:用户编号"`
	OrderSn     string  `gorm:"type:varchar(50);unique;not null;comment:订单"`
	TotalAmount float64 `gorm:"type:decimal(10,2);comment:总价格"`
	Status      int64   `gorm:"type:int(11);default:1;comment:支付状态"`
}

func (o *Order) AddOrder(db *gorm.DB) error {
	return db.Debug().Create(&o).Error
}

func (o *Order) AddOrderItem(db *gorm.DB, item []OrderItem) error {
	return db.Debug().Create(&item).Error
}

type OrderItem struct {
	gorm.Model
	OrderId      int64   `gorm:"type:int(11);not null;comment:订单编号"`
	ProductId    int64   `gorm:"type:int(11);not null;comment:商品编号"`
	ProductPrice float64 `gorm:"type:decimal(10,2);comment:商品价格"`
	Amount       float64 `gorm:"type:decimal(10,2);comment:小计"`
	Quantity     int64   `gorm:"type:int(11);not null;comment:购买数量"`
}

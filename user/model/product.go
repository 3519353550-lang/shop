package model

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name  string  `gorm:"type:varchar(30);not null;comment:商品名称"`
	Price float64 `gorm:"type:decimal(10,2);comment:价格"`
	Sock  int64   `gorm:"type:int(11);not null;comment:库存"`
}

func (p *Product) FindProductById(db *gorm.DB, ids []int64) (list []Product, err error) {
	err = db.Debug().Where("id in (?)", ids).Find(&list).Error
	return
}

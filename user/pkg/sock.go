package pkg

import (
	"context"
	"fmt"
	"zgsi/ks/shop/user/configs"
)

var ctx = context.Background()

func AddStock(productId int64, stock int) {
	key := fmt.Sprintf("Sock:%v", productId)

	for i := 0; i < stock; i++ {
		configs.Rdb.RPush(ctx, key, 1).Val()
	}
	return
}

func GetStock(productId int64) string {
	key := fmt.Sprintf("Sock:%v", productId)

	return configs.Rdb.LPop(ctx, key).Val()
}

func DelStock(productId int64, quantity int) {
	key := fmt.Sprintf("Sock:%v", productId)

	for i := 0; i < quantity; i++ {
		configs.Rdb.LLen(ctx, key).Val()
	}

}

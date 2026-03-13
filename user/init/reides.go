package init

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"zgsi/ks/shop/user/configs"
)

var ctx = context.Background()

func InitRedis() {
	RC := configs.AppConf.Redis
	Addr := fmt.Sprintf("%s:%d", RC.Host, RC.Port)
	configs.Rdb = redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: RC.Password, // no password set
		DB:       RC.Database, // use default DB
	})

	if err := configs.Rdb.Ping(ctx).Err(); err != nil {
		fmt.Println("Redis连接失败:", err)
		return
	}
	fmt.Println("Redis连接成功")

}

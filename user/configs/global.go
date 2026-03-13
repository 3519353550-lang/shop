package configs

import (
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

var (
	AppConf AddConfig
	DB      *gorm.DB
	Rdb     *redis.Client
)

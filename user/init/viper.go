package init

import (
	"fmt"
	"github.com/spf13/viper"
	"zgsi/ks/shop/user/configs"
)

func InitVip() {
	viper.SetConfigFile("../user/configs/dev.yaml")
	viper.ReadInConfig()
	viper.Unmarshal(&configs.AppConf)
	fmt.Println("配置文件加载", configs.AppConf)
}

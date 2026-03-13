package pkg

import (
	"fmt"
	"github.com/smartwalle/alipay/v3"
	"strconv"
	"zgsi/ks/shop/user/configs"
)

func AliPay(OutTradeNo string, TotalAmount float64) string {
	pay := configs.AppConf.AilPay
	var privateKey = pay.PrivateKey // 必须，上一步中使用 RSA签名验签工具 生成的私钥
	appId := pay.AppId
	client, err := alipay.New(appId, privateKey, false)
	if err != nil {
		fmt.Println(err)

	}

	var p = alipay.TradeWapPay{}
	p.NotifyURL = pay.NotifyUrl
	p.ReturnURL = pay.ReturnUrl
	p.Subject = "标题"
	p.OutTradeNo = OutTradeNo
	p.TotalAmount = strconv.FormatFloat(TotalAmount, 'f', 64, 2)
	p.ProductCode = "QUICK_WAP_WAY"

	url, err := client.TradeWapPay(p)
	if err != nil {
		fmt.Println(err)
	}

	// 这个 payURL 即是用于打开支付宝支付页面的 URL，可将输出的内容复制，到浏览器中访问该 URL 即可打开支付页面。
	var payURL = url.String()
	fmt.Println(payURL)
	return payURL
}

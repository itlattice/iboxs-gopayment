package wechat

import "github.com/itlattice/iboxs-gopayment/libs"

const (
	SCENE_DEFAULT     = "default"     //默认常规制
	SCENE_MINIPROGRAM = "miniprogram" //小程序
	SCENE_MP          = "mp"          //公众号
	SCENE_APP         = "app"         //APP
)

type WechatConfig = libs.WechatConfig

// WechatPayData 是微信一次支付请求的通用上下文。
// 各支付产品特有的参数应使用各自的强类型结构体。
type WechatPayData struct {
	Options     map[string]interface{}
	Config      *WechatConfig
	OrderInfo   libs.OrderInfo
	TradeNoInfo libs.TradeNoData
}

func GetWechatConfig() (*WechatConfig, error) {
	return libs.GetWechatConfig()
}

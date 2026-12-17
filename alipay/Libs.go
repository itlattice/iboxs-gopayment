package alipay

import "github.com/itlattice/iboxs-gopayment/libs"

type AlipayConfig = libs.AlipayConfig

// AlipayPayData 是支付宝一次支付请求的通用上下文。
// 各支付产品特有的参数应使用各自的强类型结构体。
type AlipayPayData struct {
	Options   map[string]interface{}
	Config    *AlipayConfig
	OrderInfo libs.OrderInfo
}

func GetAlipayConfig() (*AlipayConfig, error) {
	return libs.GetAlipayConfig()
}

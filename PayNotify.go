package iboxs_gopayment

import (
	"fmt"

	"github.com/itlattice/iboxs-gopayment/alipay"
	"github.com/itlattice/iboxs-gopayment/libs"
	wechatpay "github.com/itlattice/iboxs-gopayment/wechat"
)

// 支付宝回调验签（echo:是否需要输出支付宝要求的参数）
func AlipayNotify(req *libs.AlipayNotifyReuqest) (*libs.NotifyData, error) {
	if req == nil {
		return nil, fmt.Errorf("支付宝回调请求不能为空")
	}
	if req.Config == nil {
		config, err := GetAlipayConfig()
		if err != nil {
			return nil, fmt.Errorf("加载支付宝配置失败：%w", err)
		}
		req.Config = config
	}
	return alipay.NotifyCheck(req)
}

// WechatNotify 验证并解密微信支付 API v3 异步通知。
func WechatNotify(req *libs.WechatNotifyRequest) (*libs.NotifyData, error) {
	if req == nil {
		return nil, fmt.Errorf("微信回调请求不能为空")
	}
	if req.Config == nil {
		config, err := GetWechatConfig()
		if err != nil {
			return nil, fmt.Errorf("加载微信支付配置失败：%w", err)
		}
		req.Config = config
	}
	return wechatpay.NotifyCheck(req)
}

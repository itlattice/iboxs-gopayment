package wechat

import (
	"errors"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 微信支付Native支付(扫码支付)
func (data *WechatPayData) StartNativePay() (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}
	options := map[string]any{
		"appid":        data.GetAppID(SCENE_DEFAULT),
		"description":  data.OrderInfo.Subject,
		"out_trade_no": data.OrderInfo.No,
		"amount": map[string]any{
			"total":    data.OrderInfo.Amount,
			"currency": data.Config.Currency,
		},
		"notify_url": data.Config.NotifyURL,
	}
	var err error
	options, err = data.GetRequestPublicData(options)
	if err != nil {
		return nil, err
	}
	result, err := data.WechatV3Post("/v3/pay/transactions/native", options)
	if err != nil {
		return nil, err
	}
	return result, nil
}

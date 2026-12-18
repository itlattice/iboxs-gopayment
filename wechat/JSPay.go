package wechat

import (
	"errors"

	"github.com/itlattice/iboxs-gopayment/libs"
)

func (data *WechatPayData) StartJSPay(scene string, openid string) (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}
	options := map[string]any{
		"appid":        data.GetAppID(scene),
		"description":  data.OrderInfo.Subject,
		"out_trade_no": data.OrderInfo.No,
		"amount": map[string]any{
			"total":    data.OrderInfo.Amount,
			"currency": data.Config.Currency,
		},
		"payer": map[string]interface{}{
			"openid": openid,
		},
		"notify_url": data.Config.NotifyURL,
	}
	var err error
	options, err = data.GetRequestPublicData(options)
	if err != nil {
		return nil, err
	}
	result, err := data.WechatV3Post("/v3/pay/transactions/jsapi", options)
	if err != nil {
		return nil, err
	}
	return result, nil
}

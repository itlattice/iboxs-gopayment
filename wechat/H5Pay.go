package wechat

import (
	"errors"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// H5下单
func (data *WechatPayData) StartH5Pay(payer_client_ip string) (*libs.PaymentResult, error) {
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
		"scene_info": map[string]interface{}{
			"payer_client_ip": payer_client_ip,
			"h5_info": map[string]string{
				"type": "Wap",
			},
		},
	}
	var err error
	options, err = data.GetRequestPublicData(options)
	if err != nil {
		return nil, err
	}
	result, err := data.WechatV3Post("/v3/pay/transactions/h5", options)
	if err != nil {
		return nil, err
	}
	return result, nil
}

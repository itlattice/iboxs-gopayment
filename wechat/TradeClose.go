package wechat

import (
	"errors"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 关闭订单
func (data *WechatPayData) TradeClose() (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}
	options := map[string]any{}
	var err error
	options, err = data.GetRequestPublicData(options)
	if err != nil {
		return nil, err
	}
	result, err := data.WechatV3Post("/v3/pay/transactions/out-trade-no/"+data.TradeNoInfo.OutTradeNo+"/close", options)
	if err != nil {
		return nil, err
	}
	return result, nil
}

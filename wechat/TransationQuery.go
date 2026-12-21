package wechat

import (
	"errors"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 微信支付订单号查询订单
func (data *WechatPayData) TransationsIDQuery() (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}

	var err error
	if err != nil {
		return nil, err
	}
	result, err := data.WechatV3Get("/v3/pay/transactions/id/" + data.TradeNoInfo.TradeNo + "?mchid=" + data.Config.MCHID)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 商户订单号查询订单
func (data *WechatPayData) TransationsQuery() (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}

	var err error
	if err != nil {
		return nil, err
	}
	result, err := data.WechatV3Get("/v3/pay/transactions/out-trade-no/" + data.TradeNoInfo.OutTradeNo + "?mchid=" + data.Config.MCHID)
	if err != nil {
		return nil, err
	}
	return result, nil
}

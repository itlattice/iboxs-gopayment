package wechat

import (
	"errors"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 退款申请
func (data *WechatPayData) TradeRefund(out_refund_no string, amount int, total int) (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}
	options := map[string]any{
		"out_refund_no": out_refund_no,
		"amount": map[string]any{
			"refund":   amount,
			"total":    total,
			"currency": data.Config.Currency,
		},
	}
	if data.TradeNoInfo.OutTradeNo != "" {
		options["out_trade_no"] = data.TradeNoInfo.OutTradeNo
	} else if data.TradeNoInfo.TradeNo != "" {
		options["transaction_id"] = data.TradeNoInfo.TradeNo
	} else {
		return nil, errors.New("交易号和商户订单号不能同时为空")
	}
	var err error
	options, err = data.GetRequestPublicData(options)
	if err != nil {
		return nil, err
	}
	result, err := data.WechatV3Post("/v3/refund/domestic/refunds", options)
	if err != nil {
		return nil, err
	}
	return result, nil
}

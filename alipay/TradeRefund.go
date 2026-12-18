package alipay

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 统一收单交易退款接口（refund:退款金额（单位：分））
func (data *AlipayPayData) StartTradeRefund(refund int32) (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}
	options := map[string]any{}
	if data.TradeNoInfo.OutTradeNo != "" {
		options["out_trade_no"] = data.TradeNoInfo.OutTradeNo
	} else if data.TradeNoInfo.TradeNo != "" {
		options["trade_no"] = data.TradeNoInfo.TradeNo
	} else {
		return nil, errors.New("TradeNo和OutTradeNo不能同时为空")
	}
	options["refund_amount"] = float64(refund) / 100.0
	var err error
	options, err = GetRequestPublicData(data, "alipay.trade.refund", options)
	if err != nil {
		return nil, err
	}
	result, err := CurlPost(data.Config.GatewayURL, options, "json")
	if err != nil {
		return nil, err
	}
	response, ok := result["alipay_trade_refund_response"]
	if !ok {
		return nil, errors.New("alipay response is missing alipay_trade_refund_response")
	}
	body, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf("marshal alipay response: %w", err)
	}
	return &libs.PaymentResult{
		Body:        string(body),
		RequestData: options,
	}, nil
}

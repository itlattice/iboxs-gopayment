package alipay

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 统一收单交易撤销接口
func (data *AlipayPayData) StartTradeCancel() (*libs.PaymentResult, error) {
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
		return nil, errors.New("交易号和商户订单号不能同时为空")
	}
	var err error
	options, err = GetRequestPublicData(data, "alipay.trade.cancel", options, "")
	if err != nil {
		return nil, err
	}
	result, httpCode, err := CurlPost(data.Config.GatewayURL, options, "json")
	if err != nil {
		return nil, err
	}
	response, ok := result["alipay_trade_cancel_response"]
	if !ok {
		return nil, errors.New("支付宝响应缺少 alipay_trade_cancel_response 字段")
	}
	body, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf("序列化支付宝响应失败：%w", err)
	}
	return &libs.PaymentResult{
		Body:        string(body),
		HttpStatus:  httpCode,
		RequestData: options,
	}, nil
}

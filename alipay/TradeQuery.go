package alipay

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/itlattice/iboxs-gopayment/libs"
)

func (data *AlipayPayData) StartTradeQuery() (*libs.PaymentResult, error) {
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
	var err error
	options, err = GetRequestPublicData(data, "alipay.trade.query", options)
	if err != nil {
		return nil, err
	}
	result, err := CurlPost(data.Config.GatewayURL, options, "json")
	if err != nil {
		return nil, err
	}
	response, ok := result["alipay_trade_query_response"]
	if !ok {
		return nil, errors.New("alipay response is missing alipay_trade_query_response")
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

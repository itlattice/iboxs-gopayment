package alipay

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 启动付款码当面付
func (data *AlipayPayData) StartTradePay(authCode string, scene string) (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}
	options := map[string]any{
		"out_trade_no": data.OrderInfo.No,
		"total_amount": float64(data.OrderInfo.Amount) / 100,
		"subject":      data.OrderInfo.Subject,
		"auth_code":    authCode,
		"scene":        scene,
	}
	var err error
	options, err = GetRequestPublicData(data, "alipay.trade.pay", options)
	if err != nil {
		return nil, err
	}
	result, err := CurlPost(data.Config.GatewayURL, options, "json")
	if err != nil {
		return nil, err
	}
	response, ok := result["alipay_trade_pay_response"]
	if !ok {
		return nil, errors.New("alipay response is missing alipay_trade_pay_response")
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

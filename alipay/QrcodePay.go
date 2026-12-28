package alipay

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 二维码支付
func (data *AlipayPayData) StartQrCodePay() (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}
	options := map[string]any{
		"out_trade_no": data.OrderInfo.No,
		"total_amount": float64(data.OrderInfo.Amount) / 100,
		"subject":      data.OrderInfo.Subject,
		"product_code": "QR_CODE_OFFLINE",
	}
	var err error
	options, err = GetRequestPublicData(data, "alipay.trade.precreate", options, "")
	result, httpCode, err := CurlPost(data.Config.GatewayURL, options, "json")
	if err != nil {
		return nil, err
	}
	response, ok := result["alipay_trade_precreate_response"]
	if !ok {
		return nil, errors.New("支付宝响应缺少 alipay_trade_precreate_response 字段")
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

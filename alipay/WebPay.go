package alipay

import (
	"errors"
	"fmt"
	"html"
	"strings"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 启动网页支付，参数为是否是手机请求
func (data *AlipayPayData) StartWebPay(isMobile bool) (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}
	options := map[string]any{
		"out_trade_no": data.OrderInfo.No,
		"total_amount": float64(data.OrderInfo.Amount) / 100,
		"subject":      data.OrderInfo.Subject,
		"product_code": "FAST_INSTANT_TRADE_PAY",
	}
	var err error
	if isMobile && data.Config.HasMobile {
		options, err = GetRequestPublicData(data, "alipay.trade.wap.pay", options)
	} else {
		options, err = GetRequestPublicData(data, "alipay.trade.page.pay", options)
	}
	if err != nil {
		return nil, err
	}
	htmlBody := data.buildRequestForm(options)
	return &libs.PaymentResult{
		Body:        htmlBody,
		RequestData: options,
	}, nil
}

func (data *AlipayPayData) buildRequestForm(options map[string]any) string {
	gateway := ""
	charset := "utf-8"
	if data != nil && data.Config != nil {
		gateway = data.Config.GatewayURL
		if data.Config.Charset != "" {
			charset = data.Config.Charset
		}
	}
	formAction := gateway + "?charset=" + charset
	var builder strings.Builder
	builder.WriteString("正在跳转至支付页面...<form id='alipaysubmit' name='alipaysubmit' action='")
	builder.WriteString(html.EscapeString(formAction))
	builder.WriteString("' method='POST'>")
	for key, value := range options {
		if value == nil {
			continue
		}
		text := fmt.Sprint(value)
		if text == "" {
			continue
		}
		builder.WriteString("<input type='hidden' name='")
		builder.WriteString(html.EscapeString(key))
		builder.WriteString("' value='")
		builder.WriteString(html.EscapeString(strings.ReplaceAll(text, "'", "&apos;")))
		builder.WriteString("'/>")
	}
	builder.WriteString("<input type='submit' value='ok' style='display:none;'></form>")
	builder.WriteString("<script>document.forms['alipaysubmit'].submit();</script>")
	return builder.String()
}

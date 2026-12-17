package iboxs_gopayment

import (
	"github.com/itlattice/iboxs-gopayment/alipay"
	"github.com/itlattice/iboxs-gopayment/libs"
)

/*
*
支付宝网页支付（含手机端和PC端）[直接跳转]
no:单号
amount:金额（分）
orderName：订单名称
*/
func AlipayWebPay(no string, amount int, orderName string) *alipay.AlipayPayData {
	return &alipay.AlipayPayData{
		OrderInfo: libs.OrderInfo{
			No:      no,
			Amount:  int32(amount),
			Subject: orderName,
		},
	}
}

/*
  - 支付宝当面付支付(付款码扫码支付)
  - no:单号
  - amount:金额（分）
  - orderName：订单名称
  - authCode 扫到的码
  - scene ：【枚举值】
    当面付条码支付场景: bar_code
    当面付刷脸支付场景，对应的auth_code为fp开头的刷脸标识串: security_code
*/
func AlipayTradePay(no string, amount int, orderName string) *alipay.AlipayPayData {
	payObj:=&alipay.AlipayPayData{
		OrderInfo: libs.OrderInfo{
			No:      no,
			Amount:  int32(amount),
			Subject: orderName,
		},
	}
	return payObj
}

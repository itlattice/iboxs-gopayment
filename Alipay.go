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

package iboxs_gopayment

import (
	"github.com/itlattice/iboxs-gopayment/alipay"
	"github.com/itlattice/iboxs-gopayment/libs"
)

/*
* 支付宝支付类接口（含手机端和PC端）[直接跳转]
* no:单号
* amount:金额（分）
* orderName：订单名称
* 含接口
  - 支付宝网页支付
  - 支付宝当面付（付款码）
*/
func AlipayPay(no string, amount int, orderName string) *alipay.AlipayPayData {
	return &alipay.AlipayPayData{
		OrderInfo: libs.OrderInfo{
			No:      no,
			Amount:  int32(amount),
			Subject: orderName,
		},
	}
}

/*
*
支付宝交易处理类接口
含接口：
  - 交易查询接口
*/
func AlipayTradeProcess(no *libs.TradeNoData) *alipay.AlipayPayData {
	return &alipay.AlipayPayData{
		TradeNoInfo: *no,
	}
}

package iboxs_gopayment

import (
	"github.com/itlattice/iboxs-gopayment/libs"
	"github.com/itlattice/iboxs-gopayment/wechat"
)

/*
* 微信支付支付类接口
* no:单号
* amount:金额（分）
* orderName：订单名称
* 含接口
  - 支付宝网页支付
  - 支付宝当面付（付款码）
*/
func WechatPay(no string, amount int, orderName string) *wechat.WechatPayData {
	return &wechat.WechatPayData{
		OrderInfo: libs.OrderInfo{
			No:      no,
			Amount:  int32(amount),
			Subject: orderName,
		},
	}
}

/*
*
微信交易处理类接口
含接口：
  - 交易查询接口
*/
func WechatTradeProcess(no *libs.TradeNoData) *wechat.WechatPayData {
	return &wechat.WechatPayData{
		TradeNoInfo: *no,
	}
}

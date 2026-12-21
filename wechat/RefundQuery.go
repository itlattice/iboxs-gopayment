package wechat

import (
	"errors"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// 查询单笔退款（通过商户退款单号）
func (data *WechatPayData) RefundQuery(out_refund_no string) (*libs.PaymentResult, error) {
	configErr := data.ConfigHandle()
	if configErr != nil {
		return nil, errors.New("配置信息错误")
	}

	var err error
	if err != nil {
		return nil, err
	}
	result, err := data.WechatV3Get("/v3/refund/domestic/refunds/" + out_refund_no)
	if err != nil {
		return nil, err
	}
	return result, nil
}

package alipay

import (
	"errors"

	"github.com/itlattice/iboxs-gopayment/libs"
)

func (data *AlipayPayData) StartWebPay() (*libs.PaymentResult, error) {
	if data.Config==nil {
		config,configerror:=GetAlipayConfig()
		if configerror!=nil {
			return nil,errors.New("配置信息缺失")
		}
		data.SetConfig(config)
	}
	return nil, nil
}

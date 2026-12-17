package iboxs_gopayment

import (
	"testing"

	"github.com/itlattice/iboxs-gopayment/libs"
)

func TestAlipayWebPay(t *testing.T) {
	SetBasicConfig(&libs.AlipayConfig{}, nil)
	_, err := AlipayWebPay("20212541414134", 1, "测试订单").SetConfig(nil).StartWebPay()
	if err != nil {
		t.Error(err)
	}
}

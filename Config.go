package iboxs_gopayment

import (
	"github.com/itlattice/iboxs-gopayment/libs"
)

func SetBasicConfig(alipayConfig *libs.AlipayConfig, wechatConfig *libs.WechatConfig) {
	libs.SetBasicConfig(alipayConfig, wechatConfig)
}

func GetAlipayConfig() (*libs.AlipayConfig, error) {
	return libs.GetAlipayConfig()
}

func GetWechatConfig() (*libs.WechatConfig, error) {
	return libs.GetWechatConfig()
}

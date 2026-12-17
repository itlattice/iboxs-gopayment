package alipay

import "errors"

func (data *AlipayPayData) AddOptions(options map[string]interface{}) *AlipayPayData {
	if data.Options == nil {
		data.Options = make(map[string]interface{})
	}
	for key, value := range options {
		data.Options[key] = value
	}
	return data
}

func (data *AlipayPayData) SetConfig(config *AlipayConfig) *AlipayPayData {
	data.Config = config
	return data
}

func (data *AlipayPayData) ConfigHandle()(error) {
	if data.Config == nil {
		config, configerror := GetAlipayConfig()
		if configerror != nil {
			return errors.New("配置信息缺失")
		}
		data.SetConfig(config)
	}
	return nil
}
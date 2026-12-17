package libs

import (
	"errors"
	"sync"
)

var (
	configMu     sync.RWMutex
	alipayConfig *AlipayConfig
	wechatConfig *WechatConfig
)

var ErrConfigNotSet = errors.New("payment configuration is not set")

// SetBasicConfig stores payment configuration for the lifetime of the process.
func SetBasicConfig(alipay *AlipayConfig, wechat *WechatConfig) {
	configMu.Lock()
	defer configMu.Unlock()

	alipayConfig = alipay
	wechatConfig = wechat
}

func GetAlipayConfig() (*AlipayConfig, error) {
	configMu.RLock()
	defer configMu.RUnlock()

	if alipayConfig == nil {
		return nil, ErrConfigNotSet
	}
	return alipayConfig, nil
}

func GetWechatConfig() (*WechatConfig, error) {
	configMu.RLock()
	defer configMu.RUnlock()

	if wechatConfig == nil {
		return nil, ErrConfigNotSet
	}
	return wechatConfig, nil
}

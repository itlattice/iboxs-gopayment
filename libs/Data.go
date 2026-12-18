package libs

import "encoding/json/v2"

type PaymentResult struct {
	Body        string
	RequestData map[string]any
}

type OrderInfo struct {
	No      string //订单号
	Amount  int32  //账单金额
	Subject string //订单名称
}

type TradeNoData struct {
	TradeNo    string `json:"trade_no"`     //支付接口的交易编号
	OutTradeNo string `json:"out_trade_no"` // 本系统的单号
}

// AlipayConfig 保存支付宝开放平台的应用配置。
type AlipayConfig struct {
	PublicKey     string `json:"publicKey"`     // 支付宝公钥，用于验签。
	RSAPrivateKey string `json:"rsaPrivateKey"` // 应用私钥，用于请求签名。
	AppID         string `json:"appid"`         // 支付宝开放平台应用 ID。
	NotifyURL     string `json:"notify_url"`    // 异步通知地址。
	ReturnURL     string `json:"return_url"`    // 同步返回地址。
	Charset       string `json:"charset"`       // 请求与响应使用的字符编码。
	SignType      string `json:"sign_type"`     // 签名算法类型，通常为 RSA2。
	GatewayURL    string `json:"gatewayUrl"`    // 支付宝网关地址。
	HasMobile     bool   `json:"has_mobile"`    // 是否已开通手机 H5 网页支付。
}

// WechatAppIDs 保存与微信商户号绑定的各端应用 ID。
type WechatAppIDs struct {
	Default string `json:"default"` // 默认使用的应用 ID。
	App     string `json:"app"`     // 微信开放平台移动应用 ID。
	MP      string `json:"mp"`      // 微信公众号应用 ID。
	Mini    string `json:"mini"`    // 微信小程序应用 ID。
}

// WechatConfig 保存微信支付商户及接口配置。
type WechatConfig struct {
	Host                       string       `json:"host"`                       // 微信支付 API 接入点。
	MCHID                      string       `json:"mchid"`                      // 微信支付商户号。
	AppID                      WechatAppIDs `json:"appid"`                      // 已绑定商户号的各端应用 ID。
	APIKeyV3                   string       `json:"apiKeyV3"`                   // 商户 APIv3 密钥。
	APIKeyV2                   string       `json:"apiKeyV2"`                   // 商户 APIv2 密钥，付款码支付可能需要。
	NotifyURL                  string       `json:"notify_url"`                 // 异步通知地址。
	ReturnURL                  string       `json:"return_url"`                 // 同步返回地址，H5 支付需要。
	MerchantPrivateKeyFilePath string       `json:"merchantPrivateKeyFilePath"` // 商户 API 私钥证书文件路径。
	MerchantCertificateSerial  string       `json:"merchantCertificateSerial"`  // 商户 API 证书序列号。
	Currency                   string       `json:"currency"`                   // 交易币种，默认为 CNY。
	PublicKeyPath              string       `json:"publicKeyPath"`              // 微信支付平台公钥文件路径。
	PublicKeySerial            string       `json:"publicKeySerial"`            // 微信支付平台公钥 ID 或序列号。
}

/**
* 获取响应内容原文（字符串）
 */
func (result *PaymentResult) GetBody() string {
	return result.Body
}

// 获取响应内容
func (result *PaymentResult) GetResponse() (any, error) {
	var response any
	if err := json.Unmarshal([]byte(result.Body), &response); err != nil {
		return nil, err
	}
	return response, nil
}

// 获取请求的数据
func (result *PaymentResult) GetRequestData() map[string]any {
	return result.RequestData
}

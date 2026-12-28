package libs

import "encoding/json/v2"

type PaymentResult struct {
	Body         string
	HttpStatus   int
	RequestData  map[string]any // 原始请求参数。
	ResponseData map[string]any // 已解析的响应数据；为空时按 JSON 解析响应原文。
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
	if result.ResponseData != nil {
		return result.ResponseData, nil
	}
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

type PayStatus int16

const (
	PayStatus_Success   PayStatus = 100  //支付成功
	PayStatus_Fail      PayStatus = -100 //支付失败
	PayStatus_Password  PayStatus = 20   //等待密码
	PayStatus_PayWait   PayStatus = 0    //等待支付
	PayStatus_Paying    PayStatus = 10   //支付处理中
	PayStatus_PayClosed PayStatus = -90  //支付关闭
)

type NotifyData struct {
	Provider       string            // 支付渠道名称，例如 alipay 或 wechat。
	Params         map[string]string // 支付宝回调验签后的原始参数；微信回调使用 RawData 保存原始数据。
	PayStatus      PayStatus         //支付状态
	RawData        map[string]any    // 微信回调解密后的完整业务数据。
	TradeNo        string            // 支付平台交易号；支付宝对应 trade_no，微信对应 transaction_id。
	OutTradeNo     string            // 商户订单号，支付宝和微信均对应 out_trade_no。
	ReceiptAmount  string            // 商户实际收到的金额；支付宝单位为元，微信单位为分。
	BuyerPayAmount string            // 买家实际支付金额；支付宝单位为元，微信对应 payer_total，单位为分。
	Success        bool              // 是否已通过验签并成功解析通知数据。
}

type AlipayNotifyReuqest struct {
	Config *AlipayConfig     // 支付宝配置信息；为空时使用进程级默认配置。
	Params map[string]string // 支付宝异步通知的 POST 参数，包括 sign 和 sign_type。
	Echo   bool              // 是否需要由上层调用方输出支付宝要求的 success 或 fail 响应。
}

type WechatNotifyRequest struct {
	Config    *WechatConfig // 微信支付配置；为空时使用进程级默认配置。
	Body      string        // 微信支付回调的完整原始 JSON 请求体，验签时必须保持原文不变。
	Timestamp string        // 请求头 Wechatpay-Timestamp 的值，用于构造验签串。
	Nonce     string        // 请求头 Wechatpay-Nonce 的值，用于构造验签串。
	Signature string        // 请求头 Wechatpay-Signature 的 base64 编码签名。
	Serial    string        // 请求头 Wechatpay-Serial 的平台证书或平台公钥序列号。
}

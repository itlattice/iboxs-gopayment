package wechat

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"strings"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// NotifyCheck 验证并解密微信支付 API v3 异步通知。
func NotifyCheck(req *libs.WechatNotifyRequest) (*libs.NotifyData, error) {
	if req == nil {
		return nil, fmt.Errorf("微信回调请求不能为空")
	}
	if req.Config == nil {
		return nil, fmt.Errorf("微信支付配置不能为空")
	}
	if req.Body == "" {
		return nil, fmt.Errorf("微信回调请求体不能为空")
	}
	if req.Timestamp == "" || req.Nonce == "" || req.Signature == "" {
		return nil, fmt.Errorf("微信回调签名请求头不完整")
	}
	if req.Config.PublicKeySerial != "" && req.Config.PublicKeySerial != req.Serial {
		return nil, fmt.Errorf("微信支付平台公钥序列号不匹配")
	}
	if err := verifyNotifySignature(req); err != nil {
		return nil, err
	}

	var envelope struct {
		Resource *struct {
			Algorithm      string `json:"algorithm"`
			Ciphertext     string `json:"ciphertext"`
			AssociatedData string `json:"associated_data"`
			Nonce          string `json:"nonce"`
		} `json:"resource"`
	}
	if err := json.Unmarshal([]byte(req.Body), &envelope); err != nil {
		return nil, fmt.Errorf("解析微信回调请求体失败：%w", err)
	}
	if envelope.Resource == nil {
		return nil, fmt.Errorf("微信回调缺少加密资源")
	}
	if envelope.Resource.Algorithm != "AEAD_AES_256_GCM" {
		return nil, fmt.Errorf("不支持的微信回调加密算法：%q", envelope.Resource.Algorithm)
	}

	plaintext, err := decryptNotifyResource(req.Config.APIKeyV3, envelope.Resource.AssociatedData, envelope.Resource.Nonce, envelope.Resource.Ciphertext)
	if err != nil {
		return nil, err
	}
	var data map[string]any
	if err := json.Unmarshal(plaintext, &data); err != nil {
		return nil, fmt.Errorf("解析微信回调明文失败：%w", err)
	}
	amount, _ := data["amount"].(map[string]any)
	return &libs.NotifyData{
		Provider:       "wechat",
		RawData:        data,
		PayStatus:      wechatPayStatus(stringValue(data["trade_state"])),
		TradeNo:        stringValue(data["transaction_id"]),
		OutTradeNo:     stringValue(data["out_trade_no"]),
		ReceiptAmount:  numberValue(amount["total"]),
		BuyerPayAmount: numberValue(amount["payer_total"]),
		Success:        true,
	}, nil
}

func wechatPayStatus(status string) libs.PayStatus {
	switch status {
	case "SUCCESS":
		return libs.PayStatus_Success
	case "CLOSED", "REVOKED":
		return libs.PayStatus_PayClosed
	case "USERPAYING":
		return libs.PayStatus_Password
	case "NOTPAY":
		return libs.PayStatus_PayWait
	case "PAYERROR", "REFUND":
		return libs.PayStatus_Fail
	default:
		return libs.PayStatus_PayWait
	}
}

func verifyNotifySignature(req *libs.WechatNotifyRequest) error {
	keyBytes, err := os.ReadFile(req.Config.PublicKeyPath)
	if err != nil {
		return fmt.Errorf("读取微信支付平台公钥失败：%w", err)
	}
	block, _ := pem.Decode(keyBytes)
	if block == nil {
		return fmt.Errorf("微信支付平台公钥格式无效")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("解析微信支付平台公钥失败：%w", err)
	}
	publicKey, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("微信支付平台公钥不是 RSA 公钥")
	}
	signature, err := base64.StdEncoding.DecodeString(req.Signature)
	if err != nil {
		return fmt.Errorf("解码微信回调签名失败：%w", err)
	}
	content := req.Timestamp + "\n" + req.Nonce + "\n" + req.Body + "\n"
	digest := sha256.Sum256([]byte(content))
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, digest[:], signature); err != nil {
		return fmt.Errorf("微信回调签名验证失败：%w", err)
	}
	return nil
}

func decryptNotifyResource(apiKey, associatedData, nonce, ciphertext string) ([]byte, error) {
	key := []byte(apiKey)
	if len(key) != 32 {
		return nil, fmt.Errorf("微信 API v3 密钥长度必须为 32 个字节")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("创建微信回调解密器失败：%w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("创建微信回调 GCM 解密器失败：%w", err)
	}
	decoded, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("解码微信回调密文失败：%w", err)
	}
	plaintext, err := gcm.Open(nil, []byte(nonce), decoded, []byte(associatedData))
	if err != nil {
		return nil, fmt.Errorf("解密微信回调资源失败：%w", err)
	}
	return plaintext, nil
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func numberValue(value any) string {
	if value == nil {
		return ""
	}
	switch number := value.(type) {
	case float64:
		return fmt.Sprintf("%.0f", number)
	case json.Number:
		return number.String()
	case string:
		return number
	default:
		return strings.TrimSpace(fmt.Sprint(value))
	}
}

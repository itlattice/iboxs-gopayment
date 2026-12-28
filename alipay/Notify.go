package alipay

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// NotifyCheck verifies an Alipay asynchronous notification signature.
func NotifyCheck(req *libs.AlipayNotifyReuqest) (*libs.NotifyData, error) {
	if req == nil {
		return nil, fmt.Errorf("支付宝回调请求不能为空")
	}
	if req.Config == nil {
		return nil, fmt.Errorf("支付宝配置不能为空")
	}
	if len(req.Params) == 0 {
		return nil, fmt.Errorf("支付宝回调参数不能为空")
	}

	signature := strings.TrimSpace(req.Params["sign"])
	if signature == "" {
		return nil, fmt.Errorf("支付宝回调签名不能为空")
	}
	content := notifySignContent(req.Params)
	if content == "" {
		return nil, fmt.Errorf("支付宝回调待签名内容不能为空")
	}

	publicKey, err := parsePublicKey(req.Config.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("支付宝公钥解析失败：%w", err)
	}
	decodedSignature, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return nil, fmt.Errorf("支付宝回调签名解码失败：%w", err)
	}

	signType := strings.ToUpper(strings.TrimSpace(req.Params["sign_type"]))
	if signType == "" {
		signType = strings.ToUpper(strings.TrimSpace(req.Config.SignType))
	}
	if signType == "" {
		signType = "RSA2"
	}

	var hash crypto.Hash
	var digest []byte
	switch signType {
	case "RSA2":
		hash = crypto.SHA256
		sum := sha256.Sum256([]byte(content))
		digest = sum[:]
	case "RSA":
		hash = crypto.SHA1
		sum := sha1.Sum([]byte(content))
		digest = sum[:]
	default:
		return nil, fmt.Errorf("不支持的支付宝回调签名类型：%q", signType)
	}
	if err := rsa.VerifyPKCS1v15(publicKey, hash, digest, decodedSignature); err != nil {
		return nil, fmt.Errorf("支付宝回调签名验证失败：%w", err)
	}

	params := cloneNotifyParams(req.Params)
	return &libs.NotifyData{
		Provider:       "alipay",
		RawData:        params,
		PayStatus:      alipayPayStatus(req.Params["trade_status"]),
		TradeNo:        req.Params["trade_no"],
		OutTradeNo:     req.Params["out_trade_no"],
		ReceiptAmount:  alipayAmountToFen(req.Params["receipt_amount"]),
		BuyerPayAmount: alipayAmountToFen(req.Params["buyer_pay_amount"]),
		Success:        true,
	}, nil
}

func alipayAmountToFen(amount string) int64 {
	amount = strings.TrimSpace(amount)
	if amount == "" || strings.HasPrefix(amount, "-") {
		return 0
	}

	parts := strings.Split(amount, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0
	}
	for _, digit := range parts[0] {
		if digit < '0' || digit > '9' {
			return 0
		}
	}

	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole > math.MaxInt64/100 {
		return 0
	}
	fen := whole * 100
	if len(parts) == 1 {
		return fen
	}
	fraction := parts[1]
	if len(fraction) > 2 {
		return 0
	}
	for _, digit := range fraction {
		if digit < '0' || digit > '9' {
			return 0
		}
	}
	if len(fraction) == 1 {
		fraction += "0"
	}
	if fraction != "" {
		cents, err := strconv.ParseInt(fraction, 10, 64)
		if err != nil || fen > math.MaxInt64-cents {
			return 0
		}
		fen += cents
	}
	return fen
}

func alipayPayStatus(status string) libs.PayStatus {
	switch status {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		return libs.PayStatus_Success
	case "TRADE_CLOSED":
		return libs.PayStatus_PayClosed
	case "WAIT_BUYER_PAY":
		return libs.PayStatus_PayWait
	default:
		return libs.PayStatus_PayWait
	}
}

func notifySignContent(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key, value := range params {
		if key == "sign" || key == "sign_type" || value == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+params[key])
	}
	return strings.Join(parts, "&")
}

func parsePublicKey(publicKey string) (*rsa.PublicKey, error) {
	keyBytes := []byte(strings.TrimSpace(publicKey))
	if len(keyBytes) == 0 {
		return nil, fmt.Errorf("支付宝公钥不能为空")
	}
	if !strings.Contains(string(keyBytes), "-----BEGIN") {
		var wrapped strings.Builder
		for len(keyBytes) > 64 {
			wrapped.Write(keyBytes[:64])
			wrapped.WriteByte('\n')
			keyBytes = keyBytes[64:]
		}
		wrapped.Write(keyBytes)
		keyBytes = []byte("-----BEGIN PUBLIC KEY-----\n" + wrapped.String() + "\n-----END PUBLIC KEY-----")
	}
	block, _ := pem.Decode(keyBytes)
	if block == nil {
		return nil, fmt.Errorf("支付宝 RSA 公钥格式无效")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析支付宝 RSA 公钥失败：%w", err)
	}
	publicKeyResult, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("支付宝公钥不是 RSA 公钥")
	}
	return publicKeyResult, nil
}

func cloneNotifyParams(params map[string]string) map[string]any {
	clone := make(map[string]any, len(params))
	for key, value := range params {
		clone[key] = value
	}
	return clone
}

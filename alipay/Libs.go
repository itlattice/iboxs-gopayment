package alipay

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/itlattice/iboxs-gopayment/libs"
)

type AlipayConfig = libs.AlipayConfig

// AlipayPayData 是支付宝一次支付请求的通用上下文。
// 各支付产品特有的参数应使用各自的强类型结构体。
type AlipayPayData struct {
	Options     map[string]interface{}
	Config      *AlipayConfig
	OrderInfo   libs.OrderInfo
	TradeNoInfo libs.TradeNoData
}

func GetAlipayConfig() (*AlipayConfig, error) {
	return libs.GetAlipayConfig()
}

func GetRequestPublicData(data *AlipayPayData, method string, requestData map[string]any) (map[string]any, error) {
	if data == nil || data.Config == nil {
		return nil, fmt.Errorf("alipay config is not set")
	}
	params := make(map[string]any)
	for key, value := range requestData {
		params[key] = value
	}
	for key, value := range data.Options {
		params[key] = value
	}
	bizContent, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("marshal alipay business content: %w", err)
	}
	charset := data.Config.Charset
	if charset == "" {
		charset = "utf-8"
	}
	signType := data.Config.SignType
	if signType == "" {
		signType = "RSA2"
	}
	publicParams := map[string]any{
		"app_id":      data.Config.AppID,
		"method":      method,
		"format":      "JSON",
		"charset":     charset,
		"sign_type":   signType,
		"timestamp":   time.Now().Format("2006-01-02 15:04:05"),
		"version":     "1.0",
		"notify_url":  data.Config.NotifyURL,
		"return_url":  data.Config.ReturnURL,
		"biz_content": string(bizContent),
	}
	content, err := signContent(publicParams)
	if err != nil {
		return nil, err
	}
	signature, err := sign(content, data.Config.RSAPrivateKey, signType)
	if err != nil {
		return nil, err
	}
	publicParams["sign"] = signature
	return publicParams, nil
}
func signContent(params map[string]any) (string, error) {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		value := params[key]
		if value == nil {
			continue
		}
		text, err := paramString(value)
		if err != nil {
			return "", fmt.Errorf("encode parameter %q: %w", key, err)
		}
		if text == "" || strings.HasPrefix(text, "@") {
			continue
		}
		parts = append(parts, key+"="+text)
	}
	return strings.Join(parts, "&"), nil
}

func paramString(value any) (string, error) {
	if text, ok := value.(string); ok {
		return text, nil
	}
	encoded, err := json.Marshal(value)
	return string(encoded), err
}

func sign(content, privateKey, signType string) (string, error) {
	keyBytes := []byte(strings.TrimSpace(privateKey))
	if !strings.Contains(string(keyBytes), "-----BEGIN") {
		wrapped := make([]byte, 0, len(keyBytes)+64)
		for len(keyBytes) > 64 {
			wrapped = append(wrapped, keyBytes[:64]...)
			wrapped = append(wrapped, '\n')
			keyBytes = keyBytes[64:]
		}
		wrapped = append(wrapped, keyBytes...)
		keyBytes = append([]byte("-----BEGIN RSA PRIVATE KEY-----\n"), wrapped...)
		keyBytes = append(keyBytes, []byte("\n-----END RSA PRIVATE KEY-----")...)
	}
	block, _ := pem.Decode(keyBytes)
	if block == nil {
		return "", fmt.Errorf("invalid alipay RSA private key")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		parsed, parseErr := x509.ParsePKCS8PrivateKey(block.Bytes)
		if parseErr != nil {
			return "", fmt.Errorf("parse alipay RSA private key: %w", err)
		}
		var ok bool
		key, ok = parsed.(*rsa.PrivateKey)
		if !ok {
			return "", fmt.Errorf("alipay private key is not RSA")
		}
	}
	var digest []byte
	var hash crypto.Hash
	if signType == "RSA2" {
		hash = crypto.SHA256
		sum := sha256.Sum256([]byte(content))
		digest = sum[:]
	} else {
		hash = crypto.SHA1
		sum := sha1.Sum([]byte(content))
		digest = sum[:]
	}
	signed, err := rsa.SignPKCS1v15(rand.Reader, key, hash, digest)
	if err != nil {
		return "", fmt.Errorf("sign alipay request: %w", err)
	}
	return base64.StdEncoding.EncodeToString(signed), nil
}

func CurlPost(endpoint string, postData map[string]any, format string) (map[string]any, error) {
	form := url.Values{}
	for key, value := range postData {
		if value == nil {
			continue
		}
		text, err := paramString(value)
		if err != nil {
			return nil, fmt.Errorf("encode parameter %q: %w", key, err)
		}
		form.Set(key, text)
	}

	charset := "utf-8"
	if config, err := GetAlipayConfig(); err == nil && config.Charset != "" {
		charset = config.Charset
	}
	request, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create alipay request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset="+charset)

	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send alipay request: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read alipay response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("alipay returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	if !strings.EqualFold(format, "json") {
		return map[string]any{"body": string(body)}, nil
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode alipay JSON response: %w", err)
	}
	if result == nil {
		return nil, fmt.Errorf("decode alipay JSON response: expected an object")
	}
	return result, nil
}

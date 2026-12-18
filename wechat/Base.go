package wechat

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/itlattice/iboxs-gopayment/libs"
)

const requestTimeout = 30 * time.Second

func (data *WechatPayData) SetConfig(config *WechatConfig) *WechatPayData {
	data.Config = config
	return data
}

func (data *WechatPayData) AddOptions(options map[string]interface{}) *WechatPayData {
	if data.Options == nil {
		data.Options = make(map[string]interface{})
	}
	for key, value := range options {
		data.Options[key] = value
	}
	return data
}

func (data *WechatPayData) ConfigHandle() error {
	if data.Config == nil {
		config, configErr := GetWechatConfig()
		if configErr != nil {
			return errors.New("配置信息缺失")
		}
		data.SetConfig(config)
	}
	return nil
}

func (data *WechatPayData) GetAppID(scene string) string {
	if data == nil || data.Config == nil {
		return ""
	}
	config := data.Config.AppID
	var appID string
	switch scene {
	case SCENE_APP:
		appID = config.App
	case SCENE_MINIPROGRAM:
		appID = config.Mini
	case SCENE_MP:
		appID = config.MP
	}
	if appID == "" {
		return config.Default
	}
	return appID
}

func (data *WechatPayData) GetRequestPublicData(requestData map[string]any) (map[string]any, error) {
	if data == nil || data.Config == nil {
		return nil, fmt.Errorf("wechat config is not set")
	}
	params := make(map[string]any, len(requestData)+len(data.Options)+1)
	for key, value := range requestData {
		params[key] = value
	}
	for key, value := range data.Options {
		params[key] = value
	}
	params["mchid"] = data.Config.MCHID
	return params, nil
}

func (data *WechatPayData) WechatV3Post(urlPath string, params map[string]any) (*libs.PaymentResult, error) {
	if data == nil || data.Config == nil {
		return nil, fmt.Errorf("wechat config is not set")
	}
	endpoint := strings.TrimRight(data.Config.Host, "/") + "/" + strings.TrimLeft(urlPath, "/")
	authorization, body, err := data.getAuthorzation(endpoint, params, http.MethodPost)
	if err != nil {
		return nil, fmt.Errorf("wechat v3 request signing: %w", err)
	}
	headers := map[string]string{
		"Authorization": authorization,
		"Accept":        "application/json",
		"Content-Type":  "application/json",
		"User-Agent":    "iboxs-gopayment",
	}
	result, err := doJSONRequest(http.MethodPost, endpoint, headers, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	result.RequestData = params
	return result, nil
}

func JsonPost(endpoint string, headers map[string]string, data string) (map[string]any, error) {
	result, err := doJSONRequest(http.MethodPost, endpoint, headers, strings.NewReader(data))
	if err != nil {
		return nil, err
	}
	response, err := result.GetResponse()
	if err != nil {
		return nil, fmt.Errorf("decode wechat JSON response: %w", err)
	}
	object, ok := response.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("decode wechat JSON response: expected an object")
	}
	return object, nil
}

func HttpGet(endpoint string, headers map[string]string) (map[string]any, error) {
	result, err := doJSONRequest(http.MethodGet, endpoint, headers, nil)
	if err != nil {
		return nil, err
	}
	response, err := result.GetResponse()
	if err != nil {
		return nil, fmt.Errorf("decode wechat JSON response: %w", err)
	}
	object, ok := response.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("decode wechat JSON response: expected an object")
	}
	return object, nil
}

func doJSONRequest(method, endpoint string, headers map[string]string, body io.Reader) (*libs.PaymentResult, error) {
	request, err := http.NewRequest(method, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("create wechat request: %w", err)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := (&http.Client{Timeout: requestTimeout}).Do(request)
	if err != nil {
		return nil, fmt.Errorf("send wechat request: %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read wechat response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("wechat returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	return &libs.PaymentResult{Body: string(responseBody)}, nil
}

func (data *WechatPayData) getAuthorzation(endpoint string, params map[string]any, method string) (string, string, error) {
	if data == nil || data.Config == nil {
		return "", "", fmt.Errorf("wechat config is not set")
	}
	parsedURL, err := url.Parse(endpoint)
	if err != nil {
		return "", "", fmt.Errorf("parse request URL: %w", err)
	}
	body := ""
	method = strings.ToUpper(method)
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
		encoded, marshalErr := json.Marshal(params)
		if marshalErr != nil {
			return "", "", fmt.Errorf("marshal request body: %w", marshalErr)
		}
		body = string(encoded)
	}
	nonce, err := getRandStr(32)
	if err != nil {
		return "", "", err
	}
	timestamp := time.Now().Unix()
	path := parsedURL.EscapedPath()
	if path == "" {
		path = "/"
	}
	if parsedURL.RawQuery != "" {
		path += "?" + parsedURL.RawQuery
	}
	signContent := fmt.Sprintf("%s\n%s\n%d\n%s\n%s\n", method, path, timestamp, nonce, body)
	privateKey, err := os.ReadFile(data.Config.MerchantPrivateKeyFilePath)
	if err != nil {
		return "", "", fmt.Errorf("read merchant private key: %w", err)
	}
	signature, err := rsaSHA256Sign(signContent, privateKey)
	if err != nil {
		return "", "", err
	}
	authorization := fmt.Sprintf("WECHATPAY2-SHA256-RSA2048 mchid=\"%s\",nonce_str=\"%s\",signature=\"%s\",timestamp=\"%d\",serial_no=\"%s\"", data.Config.MCHID, nonce, signature, timestamp, data.Config.MerchantCertificateSerial)
	return authorization, body, nil
}

func rsaSHA256Sign(content string, privateKeyPEM []byte) (string, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return "", errors.New("invalid merchant private key PEM")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		parsed, parseErr := x509.ParsePKCS8PrivateKey(block.Bytes)
		if parseErr != nil {
			return "", fmt.Errorf("parse merchant private key: %w", parseErr)
		}
		var ok bool
		key, ok = parsed.(*rsa.PrivateKey)
		if !ok {
			return "", errors.New("merchant private key is not RSA")
		}
	}
	normalized := strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "")
	digest := sha256.Sum256([]byte(normalized))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign wechat request: %w", err)
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func getRandStr(length int) (string, error) {
	if length < 0 {
		return "", errors.New("random string length must not be negative")
	}
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	randomBytes := make([]byte, length)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	for index, value := range randomBytes {
		result[index] = alphabet[int(value)%len(alphabet)]
	}
	return string(result), nil
}

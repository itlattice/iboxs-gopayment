package wechat

import (
	"crypto/md5" // 微信支付 API v2 要求的兼容签名算法。
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/itlattice/iboxs-gopayment/libs"
)

// StartPaycodePay 发起微信付款码支付，金额单位为分。
func (data *WechatPayData) StartPaycodePay(authCode string, clientIP string) (*libs.PaymentResult, error) {
	if data == nil {
		return nil, fmt.Errorf("微信支付请求数据不能为空")
	}
	if err := data.ConfigHandle(); err != nil {
		return nil, fmt.Errorf("配置信息错误：%w", err)
	}
	options := map[string]any{
		"appid":            data.GetAppID(SCENE_DEFAULT),
		"mch_id":           data.Config.MCHID,
		"body":             data.OrderInfo.Subject,
		"out_trade_no":     data.OrderInfo.No,
		"total_fee":        data.OrderInfo.Amount,
		"spbill_create_ip": clientIP,
		"auth_code":        authCode,
	}
	return data.wechatV2Post("https://api.mch.weixin.qq.com/pay/micropay", options)
}

func (data *WechatPayData) wechatV2Post(endpoint string, options map[string]any) (*libs.PaymentResult, error) {
	if data == nil || data.Config == nil || data.Config.APIKeyV2 == "" {
		return nil, fmt.Errorf("微信支付 API v2 密钥未设置")
	}
	params := make(map[string]any, len(options)+3)
	for key, value := range options {
		params[key] = value
	}
	nonce, err := GetRandStr(32)
	if err != nil {
		return nil, err
	}
	params["nonce_str"] = nonce
	params["sign_type"] = "MD5"
	params["sign"] = getSign(params, data.Config.APIKeyV2)
	body, err := arrayToXML(params)
	if err != nil {
		return nil, err
	}
	result, err := postXML(endpoint, body)
	if err != nil {
		return nil, err
	}
	parsed, err := xmlToData(result.Body)
	if err != nil {
		return nil, err
	}
	result.RequestData = params
	result.ResponseData = parsed
	return result, nil
}

// xmlToData 解析微信支付 v2 的平面 XML 响应。
func xmlToData(body string) (map[string]any, error) {
	decoder := xml.NewDecoder(strings.NewReader(body))
	var root struct {
		XMLName xml.Name `xml:"xml"`
		Fields  []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	}
	if err := decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("解析微信 XML 响应失败：%w", err)
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("解析微信 XML 响应失败：%w", err)
		}
		if text, ok := token.(xml.CharData); !ok || strings.TrimSpace(string(text)) != "" {
			return nil, fmt.Errorf("解析微信 XML 响应失败：根元素后存在额外内容")
		}
	}
	values := make(map[string]any, len(root.Fields))
	for _, field := range root.Fields {
		if _, exists := values[field.XMLName.Local]; exists {
			return nil, fmt.Errorf("解析微信 XML 响应失败：字段 %s 重复", field.XMLName.Local)
		}
		values[field.XMLName.Local] = field.Value
	}
	return values, nil
}

func postXML(endpoint, body string) (*libs.PaymentResult, error) {
	request, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("创建微信请求失败：%w", err)
	}
	request.Header.Set("Content-Type", "text/xml; charset=utf-8")
	response, err := (&http.Client{Timeout: requestTimeout}).Do(request)
	if err != nil {
		return nil, fmt.Errorf("发送微信请求失败：%w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("读取微信响应失败：%w", err)
	}
	return &libs.PaymentResult{Body: string(responseBody), HttpStatus: response.StatusCode}, nil
}

func arrayToXML(options map[string]any) (string, error) {
	var builder strings.Builder
	encoder := xml.NewEncoder(&builder)
	root := xml.StartElement{Name: xml.Name{Local: "xml"}}
	if err := encoder.EncodeToken(root); err != nil {
		return "", fmt.Errorf("编码微信 XML 请求失败：%w", err)
	}
	keys := make([]string, 0, len(options))
	for key := range options {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if options[key] == nil {
			continue
		}
		element := xml.StartElement{Name: xml.Name{Local: key}}
		if err := encoder.EncodeElement(fmt.Sprint(options[key]), element); err != nil {
			return "", fmt.Errorf("编码微信 XML 请求字段 %s 失败：%w", key, err)
		}
	}
	if err := encoder.EncodeToken(root.End()); err != nil {
		return "", fmt.Errorf("编码微信 XML 请求失败：%w", err)
	}
	if err := encoder.Flush(); err != nil {
		return "", fmt.Errorf("编码微信 XML 请求失败：%w", err)
	}
	return builder.String(), nil
}

// getSign 按微信支付 API v2 规则生成大写 MD5 签名。
func getSign(options map[string]any, key string) string {
	keys := make([]string, 0, len(options))
	for name, value := range options {
		if name != "sign" && value != nil && fmt.Sprint(value) != "" {
			keys = append(keys, name)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys)+1)
	for _, name := range keys {
		parts = append(parts, name+"="+fmt.Sprint(options[name]))
	}
	parts = append(parts, "key="+key)
	sum := md5.Sum([]byte(strings.Join(parts, "&")))
	return strings.ToUpper(fmt.Sprintf("%x", sum))
}

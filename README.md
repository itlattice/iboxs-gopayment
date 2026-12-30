# iboxs-gopayment

> 项目仍在开发中，暂不建议用于生产环境。接入前请自行验证支付流程、回调及第三方平台行为。

请以 [GitHub 仓库](https://github.com/itlattice/iboxs-gopayment)为准，其他渠道不一定是最新版本。

## 安装

项目 `go.mod` 当前声明的 Go 版本为 `1.27.3`。

```bash
go get github.com/itlattice/iboxs-gopayment
```

## 配置

使用前调用 `SetBasicConfig` 设置支付渠道配置。每次调用会同时替换支付宝和微信配置，不使用的渠道可传 `nil`。请从安全的配置来源读取密钥，不要将真实密钥提交到代码仓库。

```go
import (
    payment "github.com/itlattice/iboxs-gopayment"
    "github.com/itlattice/iboxs-gopayment/libs"
)

payment.SetBasicConfig(&libs.AlipayConfig{
    AppID:         "支付宝应用ID",
    PublicKey:     "支付宝公钥",
    RSAPrivateKey: "应用私钥",
    NotifyURL:     "https://example.com/alipay/notify",
    ReturnURL:     "https://example.com/alipay/return",
    Charset:       "utf-8",
    SignType:      "RSA2",
    GatewayURL:    "支付宝网关地址",
}, &libs.WechatConfig{
    Host:                       "https://api.mch.weixin.qq.com",
    MCHID:                      "微信商户号",
    AppID:                      libs.WechatAppIDs{Default: "微信应用ID"},
    APIKeyV3:                   "APIv3密钥",
    NotifyURL:                  "https://example.com/wechat/notify",
    MerchantPrivateKeyFilePath: "商户私钥文件路径",
    MerchantCertificateSerial:  "商户证书序列号",
    Currency:                   "CNY",
    PublicKeyPath:              "微信支付公钥文件路径",
    PublicKeySerial:            "微信支付公钥ID",
})
```

## 发起支付

订单号应由商户保证唯一；金额单位为**分**，以下示例的 `100` 表示 1 元。

### 支付宝网页支付

返回内容为自动提交的 HTML 表单，可在服务端将其作为 HTML 响应。

```go
result, err := payment.AlipayPay("商户订单号", 100, "订单标题").StartWebPay(false, "")
if err != nil {
    return err
}
html := result.GetBody()
_ = html // 将 HTML 返回给浏览器
```

### 微信 Native 支付

成功时可从接口响应中获取 `code_url`，生成付款二维码。

```go
result, err := payment.WechatPay("商户订单号", 100, "订单标题").StartNativePay()
if err != nil {
    return err
}
response, err := result.GetResponse()
if err != nil {
    return err
}
_ = response
```

### 其他支付方式

以下方法均在 `payment.AlipayPay(订单号, 金额, 标题)` 或 `payment.WechatPay(订单号, 金额, 标题)` 返回的对象上调用，并返回 `(*libs.PaymentResult, error)`。

| 渠道 | 方式 | 方法及参数 |
| --- | --- | --- |
| 支付宝 | 扫码支付 | `StartQrCodePay()` |
| 支付宝 | 付款码支付 | `StartTradePay(authCode, scene)`，例如 `scene` 为 `"bar_code"` |
| 微信 | 公众号或小程序 JSAPI | `StartJSPay(scene, openid)` |
| 微信 | H5 支付 | `StartH5Pay(payerClientIP)` |
| 微信 | 付款码支付 | `StartPaycodePay(authCode, clientIP)`，使用 API v2 密钥 |

微信 JSAPI 的 `scene` 可使用 `wechat.SCENE_MP`（公众号）或 `wechat.SCENE_MINIPROGRAM`（小程序），需导入 `github.com/itlattice/iboxs-gopayment/wechat` 并配置对应的 `AppID.MP` 或 `AppID.Mini`。JSAPI 下单响应还需由接入方按微信要求处理后调起支付。

注意：当前 `StartWebPay(true, ...)` 实际调用的是支付宝扫码支付；`returnUrl` 参数在当前实现中未使用。

## 交易查询、退款和关闭

通过 `libs.TradeNoData` 指定商户订单号 `OutTradeNo` 或支付平台交易号 `TradeNo`，再创建对应的交易处理对象：

```go
trade := payment.WechatTradeProcess(&libs.TradeNoData{
    OutTradeNo: "商户订单号",
})

// 查询订单；查询和退款均会请求支付平台。
result, err := trade.TransationsQuery()
if err != nil {
    return err
}
_ = result.GetBody()

// 退款金额和原订单金额均以分为单位；退款单号由商户生成并保证唯一。
result, err = trade.TradeRefund("商户退款单号", 100, 100)
if err != nil {
    return err
}
_ = result.GetBody()
```

以上查询与退款仅为独立用法示例，实际业务应确认交易状态及退款条件后再发起退款。

| 渠道 | 操作 | 交易处理对象的方法 |
| --- | --- | --- |
| 支付宝 | 查询交易 | `StartTradeQuery()` |
| 支付宝 | 退款 | `StartTradeRefund(refund)`，金额单位为分 |
| 支付宝 | 查询退款 | `StartRefundQuery(outRequestNo)`，传入退款请求号 |
| 支付宝 | 关闭交易 | `StartTradeClose()` |
| 支付宝 | 撤销交易 | `StartTradeCancel()` |
| 微信 | 按商户订单号查询 | `TransationsQuery()`，使用 `OutTradeNo` |
| 微信 | 按微信交易号查询 | `TransationsIDQuery()`，使用 `TradeNo` |
| 微信 | 退款 | `TradeRefund(outRefundNo, amount, total)`，金额单位为分 |
| 微信 | 查询退款 | `RefundQuery(outRefundNo)` |
| 微信 | 关闭交易 | `TradeClose()`，使用 `OutTradeNo` |

支付宝交易处理对象通过 `payment.AlipayTradeProcess(&libs.TradeNoData{OutTradeNo: "商户订单号"})` 创建。当前支付宝退款方法没有暴露退款请求号参数；查询退款时请根据实际退款情况及支付宝规则传入请求号。

## 结果与回调

`GetBody` 返回响应原文；`GetResponse` 返回已解析的数据或解析 JSON 原文。支付宝网页支付返回的是 HTML，不应使用 `GetResponse` 解析。还需检查平台返回的业务状态，不能仅凭 `err == nil` 判断支付或退款成功。

发起支付或收到同步响应不代表支付成功。异步通知可分别通过 `payment.AlipayNotify` 和 `payment.WechatNotify` 验签解析；微信回调须保留原始请求体及签名相关请求头。业务处理时还应核对订单和金额，并按平台要求响应通知。

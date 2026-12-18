# CLAUDE.md

本文件用于指导 Claude Code（claude.ai/code）在本仓库中进行开发。

## 项目状态

本仓库是一个仍在开发中的 Go 支付库。当前 README 明确提示项目暂不建议使用。除非已经验证对应支付流程和第三方支付平台行为，否则不要将该项目视为生产就绪。

## 常用命令

模块在 `go.mod` 中声明使用 Go `1.27.3`。

```bash
# 格式化修改过的 Go 文件
gofmt -w path/to/file.go

# 构建全部包
go build ./...

# 运行全部测试
go test ./...

# 运行单个包的测试
go test ./wechat

# 按名称运行单个测试
go test ./wechat -run '^TestWechatV3PostSignsAndSendsRequest$' -count=1

# 使用 race detector 运行测试
go test -race ./...

# 使用 Go 工具链进行静态检查
go vet ./...
```

仓库当前没有专用 lint 配置。除非后续新增 lint 配置，否则使用 `gofmt` 和 `go vet` 即可。

根目录的 `payment_test.go` 包含面向支付宝 provider 的测试，这些测试使用配置中的凭据和 endpoint，可能会访问外部支付 API，或写入 `testwebpay.html`。除非已经隔离这些测试或控制好外部依赖，否则不要把根目录完整测试套件当作纯离线测试使用。`wechat` 包的测试使用本地测试服务器和临时生成的 RSA 密钥。

## 架构

### 对外门面

根包名为 `github.com/itlattice/iboxs-gopayment`：

- `Config.go` 将全局配置操作转发给 `libs`。
- `Alipay.go` 使用通用订单字段构造 `alipay.AlipayPayData` 和交易处理数据。
- `WechatPay.go` 使用通用订单字段构造 `wechat.WechatPayData`。

这些文件是便捷入口，不承载具体的支付 provider 实现。

### 共享状态和数据模型

`libs/Config.go` 负责进程级的支付宝和微信配置，并使用 `RWMutex` 保护访问。`SetBasicConfig` 会同时替换两个配置指针；provider 代码可以使用显式设置的配置，也可以通过 `ConfigHandle` 延迟加载全局配置。

`libs/Data.go` 定义了：

- `OrderInfo`：订单号、金额和订单标题。
- `TradeNoData`：provider 交易号和商户订单号。
- `AlipayConfig`、`WechatConfig`：凭据、endpoint、通知地址和密钥路径等配置。
- `PaymentResult`：保存原始响应 body 和请求数据，并提供响应解析辅助方法。

不要在 provider 包中新增第二套配置存储。应保持原始响应数据（`PaymentResult.Body`）和解析后的响应数据（`GetResponse`）之间的区别。

### 支付宝流程

`alipay` 将通用请求机制与具体产品操作分开：

- `alipay/Libs.go` 负责 options 管理和配置延迟加载。
- `alipay/Base.go` 构造带签名的公共参数，执行 RSA 签名，并发送 form-encoded HTTP 请求。
- `alipay/WebPay.go`、`TradePay.go`、`TradeQuery.go`、`TradeRefund.go` 和 `RefundQuery.go` 构造具体产品的请求参数，并调用共享辅助方法。

新增支付宝操作时，将 provider 无关的订单/交易数据放在 `libs`，将签名和 HTTP 行为放在 `alipay/Base.go`，将 endpoint 专用的 payload 构造放在对应的操作文件中。

### 微信流程

`wechat` 使用相同的分层方式：

- `wechat/Libs.go` 定义 `WechatPayData`、配置设置/加载逻辑和通用请求上下文。
- `wechat/Base.go` 负责 options 合并、AppID 场景选择、JSON HTTP 请求、微信支付 API v3 授权、RSA-SHA256 签名、nonce 生成和 `PaymentResult` 创建。
- `wechat/JSPay.go` 构造 JSAPI 支付 payload，并调用 `WechatV3Post`。

微信 v3 签名针对实际发送的完整请求 path/query 和完整 JSON body 进行签名。修改 JSON 编码、URL 构造、nonce/timestamp、私钥解析或 Authorization header 格式都可能导致请求失效；修改这条链路时应同步更新本地签名测试。

`WechatConfig` 同时包含 API v2/v3 密钥以及商户私钥/证书元数据。应根据 endpoint 使用对应凭据，不要将 API v2 行为套用到 v3 签名流程。

## 修改指引

- 新增抽象前，先遵循现有的 provider 边界和类型别名模式。
- provider 专用 payload 放在对应 provider 包中，通用订单/结果类型放在 `libs`。
- 保持 `PaymentResult` 的既有行为，以便调用方获取原始响应 body 和原始请求数据。
- 修改 HTTP 行为时，使用本地 `httptest` 测试状态码处理和 JSON 解码；单元测试不应依赖真实支付宝或微信凭据。
- 修改项目级假设时检查 `README.md` 和 `go.mod`；当前 README 只说明项目仍处于开发阶段。
- 涉及结构体的，需要在结构体后面增加具体说明说明该元素的中文名称，便于后续开发和维护。
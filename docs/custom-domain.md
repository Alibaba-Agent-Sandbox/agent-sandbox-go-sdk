# 绑定和管理自定义域名

在所选地域准备 DNS 记录和证书，再用 RAM 身份创建绑定。配置或更换证书之后，可查看详情确认当前域名与 TLS 设置。[配置凭据](configuration.md)

[初始化客户端](control.md#如何调用资源方法) · [读取请求 ID](control.md#读取请求-id-和公共响应信息)

**绑定与解除**　[`Create`](#customdomaincreate)、[`Delete`](#customdomaindelete)

**查找或更新绑定**　[`List`](#customdomainlist)、[`GetInfo`](#customdomaingetinfo)、[`Update`](#customdomainupdate)

## CustomDomain

这些操作使用配置地域的 Sandbox/2026-08-20 接口。服务以 PEM 文本接收域名证书及私钥，权限取决于客户端配置的 RAM 身份。

以下 Go 示例使用新加坡地域端点 `https://sandbox.ap-southeast-1.aliyuncs.com`。示例以 `*.sandbox.example.com` 代替实际提交的通配符域名，描述也已脱敏。在这次调用中，服务返回 `api.sandbox.example.com`。各段中的 `domainName` 均为创建时提交的通配符域名，输出中的 `true` 表示本次响应带有请求 ID。

### CustomDomain.Create

**入参**

以 `sandbox.example.com` 为基础域名时，在 DNS 服务中添加两条 CNAME 记录。

| DNS 记录名 | CNAME 目标 |
| --- | --- |
| `api.sandbox.example.com` | 平台为本地域分配的控制链路 CNAME |
| `*.sandbox.example.com` | 平台为本账号、本地域分配的数据链路 CNAME |

创建时填写非空证书名，提供覆盖通配符域名的 PEM 证书链和匹配的未加密 RSA 私钥。下例省略 `TLSConfig`，使用服务默认配置。[阿里云自定义域名说明](https://help.aliyun.com/zh/agent-sandbox/custom-domain-name)

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `DomainName` | `*string` | 非必填 | 自定义域名 |
| `Description` | `*string` | 非必填 | 自定义域名的描述信息 |
| `CertConfig` | `*RegionalCertConfig` | 非必填 | 域名使用的 HTTPS 证书配置 |
| `CertConfig.CertName` | `*string` | 非必填 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 非必填 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 非必填 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfig` | 非必填 | 域名使用的 TLS 协议配置 |
| `TLSConfig.MaxVersion` | `*string` | 非必填 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 非必填 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 非必填 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |

**出参**

返回 `*sandbox.CustomDomainCreateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `DomainName` | `*string` | 可缺 | 自定义域名 |
| `Description` | `*string` | 可缺 | 自定义域名的描述 |
| `CreatedAt` | `*int64` | 可缺 | 域名的创建时间，Unix 时间戳，单位为毫秒 |
| `UpdatedAt` | `*int64` | 可缺 | 域名的最后更新时间，Unix 时间戳，单位为毫秒 |
| `CertConfig` | `*RegionalCertConfigInfo` | 可缺 | 域名使用的 HTTPS 证书配置 |
| `CertConfig.CertName` | `*string` | 可缺 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 可缺 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 可缺 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfigInfo` | 可缺 | 域名使用的 TLS 协议配置 |
| `TLSConfig.MaxVersion` | `*string` | 可缺 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 可缺 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 可缺 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
domainName := "*.sandbox.example.com" // 替换为自己的通配符域名
certificatePEM, err := os.ReadFile("fullchain.pem")
if err != nil { return err }
privateKeyPEM, err := os.ReadFile("privkey.pem")
if err != nil { return err }

result, err := client.CustomDomain.Create(ctx, sandbox.CreateCustomDomainRequest{
    DomainName:  sandbox.Ptr(domainName),
    Description: sandbox.Ptr("示例域名"),
    CertConfig: &sandbox.RegionalCertConfig{
        CertName:    sandbox.Ptr("sdk-domain-acceptance"),
        Certificate: sandbox.Ptr(string(certificatePEM)),
        PrivateKey:  sandbox.Ptr(string(privateKeyPEM)),
    },
})
if err != nil { return err }
if result.DomainName != nil && result.Description != nil {
    fmt.Println(*result.DomainName, *result.Description)
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

**实际输出**

```text
api.sandbox.example.com 示例域名
200 true
```

### CustomDomain.List

服务返回非空游标时，分页器用该游标继续查询。若服务只返回数字页码、每页条数和总数，分页器按实际返回的页码计算下一页。使用 `page.NextPage(ctx)` 读取后续页，读到 `io.EOF` 时结束。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `MaxResults` | `*int32` | 非必填 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 非必填 | 下一页分页标记，供后续查询使用 |
| `PageNumber` | `*int` | 非必填 | 数字分页的页号，从 1 开始 |
| `PageSize` | `*int` | 非必填 | 数字分页的每页条数 |

**出参**

返回 `*sandbox.CustomDomainPage`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `CustomDomains` | `[]RegionalCustomDomainRespInfo` | 必返 | 自定义域名 |
| `CustomDomains[].DomainName` | `*string` | 可缺 | 自定义域名 |
| `CustomDomains[].Description` | `*string` | 可缺 | 自定义域名的描述 |
| `CustomDomains[].CreatedAt` | `*int64` | 可缺 | 域名的创建时间，Unix 时间戳，单位为毫秒 |
| `CustomDomains[].UpdatedAt` | `*int64` | 可缺 | 域名的最后更新时间，Unix 时间戳，单位为毫秒 |
| `CustomDomains[].CertConfig` | `*RegionalCertConfigInfo` | 可缺 | 域名使用的 HTTPS 证书配置 |
| `CustomDomains[].CertConfig.CertName` | `*string` | 可缺 | 证书名称，用于在控制台标识该证书 |
| `CustomDomains[].CertConfig.Certificate` | `*string` | 可缺 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CustomDomains[].CertConfig.PrivateKey` | `*string` | 可缺 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `CustomDomains[].TLSConfig` | `*RegionalTLSConfigInfo` | 可缺 | 域名使用的 TLS 协议配置 |
| `CustomDomains[].TLSConfig.MaxVersion` | `*string` | 可缺 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `CustomDomains[].TLSConfig.MinVersion` | `*string` | 可缺 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `CustomDomains[].TLSConfig.CipherSuites` | `[]string` | 可缺 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |
| `Total` | `*int64` | 可缺 | 匹配查询的域名总数 |
| `HasMore` | `*bool` | 可缺 | 是否有下一页 |
| `NextOffset` | `*int32` | 可缺 | 下一页偏移量 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `Message` | `*string` | 可缺 | 结果说明 |
| `MaxResults` | `*int32` | 可缺 | 每页最多返回的记录数 |
| `NextToken` | `*string` | 可缺 | 下一页游标 |
| `PageNumber` | `*int` | 可缺 | 本次返回的数字页号 |
| `PageSize` | `*int` | 可缺 | 本次返回的数字页长 |
| `Success` | `*bool` | 可缺 | 服务返回的操作结果 |
| `HTTPStatusCode` | `*int` | 可缺 | 服务正文记录的 HTTP 状态码 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
page, err := client.CustomDomain.List(ctx, sandbox.ListCustomDomainsRequest{
    PageNumber: sandbox.Ptr(1),
    PageSize:   sandbox.Ptr(50),
})
if err != nil { return err }

name := "api." + strings.TrimPrefix(domainName, "*.")
for _, item := range page.CustomDomains {
    if item.DomainName != nil && *item.DomainName == name && item.Description != nil {
        fmt.Println(*item.DomainName, *item.Description)
    }
}
fmt.Println(page.ResponseMetadata.StatusCode, page.ResponseMetadata.RequestID != "")
```

本操作的业务成功码为字符串 `"200"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。

**实际输出**

```text
api.sandbox.example.com 示例域名
200 true
```

本次创建后首次查询列表尚未找到该域名，随后用相同条件在第 1 页读到了它。要继续读取，请使用 `page.NextPage(ctx)`。杭州另一次按每页 1 条读取第 1 页时得到 HTTP 200，列表为空，请求 ID 有值。

### CustomDomain.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `DomainName` | `string` | 必填 | 自定义域名 |

**出参**

返回 `*sandbox.CustomDomainGetResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `DomainName` | `*string` | 可缺 | 自定义域名 |
| `Description` | `*string` | 可缺 | 自定义域名的描述 |
| `CreatedAt` | `*int64` | 可缺 | 域名的创建时间，Unix 时间戳，单位为毫秒 |
| `UpdatedAt` | `*int64` | 可缺 | 域名的最后更新时间，Unix 时间戳，单位为毫秒 |
| `CertConfig` | `*RegionalCertConfigInfo` | 可缺 | 域名使用的 HTTPS 证书配置 |
| `CertConfig.CertName` | `*string` | 可缺 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 可缺 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 可缺 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfigInfo` | 可缺 | 域名使用的 TLS 协议配置 |
| `TLSConfig.MaxVersion` | `*string` | 可缺 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 可缺 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 可缺 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.CustomDomain.GetInfo(ctx, sandbox.GetCustomDomainRequest{
    DomainName: domainName,
})
if err != nil { return err }
if result.DomainName != nil && result.Description != nil {
    fmt.Println(*result.DomainName, *result.Description)
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

**实际输出**

```text
api.sandbox.example.com 示例域名
200 true
```

杭州查询一个未注册的域名时返回 HTTP 404，错误类型为 `*sandbox.APIError`，`Code` 为 `NotFound`，`RequestID` 有值。

### CustomDomain.Update

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `DomainName` | `string` | 必填 | 域名 |
| `Description` | `*string` | 非必填 | 自定义域名的新描述信息 |
| `CertConfig` | `*RegionalCertConfig` | 非必填 | 域名使用的新 HTTPS 证书配置。传入后整体覆盖原有配置 |
| `CertConfig.CertName` | `*string` | 非必填 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 非必填 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 非必填 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfig` | 非必填 | 域名使用的新 TLS 协议配置。传入后整体覆盖原有配置 |
| `TLSConfig.MaxVersion` | `*string` | 非必填 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 非必填 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 非必填 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |

**出参**

返回 `*sandbox.CustomDomainUpdateResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `DomainName` | `*string` | 可缺 | 自定义域名 |
| `Description` | `*string` | 可缺 | 自定义域名的描述 |
| `CreatedAt` | `*int64` | 可缺 | 域名的创建时间，Unix 时间戳，单位为毫秒 |
| `UpdatedAt` | `*int64` | 可缺 | 域名的最后更新时间，Unix 时间戳，单位为毫秒 |
| `CertConfig` | `*RegionalCertConfigInfo` | 可缺 | 域名使用的 HTTPS 证书配置 |
| `CertConfig.CertName` | `*string` | 可缺 | 证书名称，用于在控制台标识该证书 |
| `CertConfig.Certificate` | `*string` | 可缺 | PEM 格式的证书公钥内容，包含完整的证书链 |
| `CertConfig.PrivateKey` | `*string` | 可缺 | 服务端加密保存的证书私钥，查询时不返回明文 |
| `TLSConfig` | `*RegionalTLSConfigInfo` | 可缺 | 域名使用的 TLS 协议配置 |
| `TLSConfig.MaxVersion` | `*string` | 可缺 | 允许的最高 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.MinVersion` | `*string` | 可缺 | 允许的最低 TLS 协议版本。取值示例：TLSv1.2、TLSv1.3。不配置时使用服务端默认值，不要传入空字符串 |
| `TLSConfig.CipherSuites` | `[]string` | 可缺 | 允许使用的 TLS 加密套件列表。不配置时使用服务端默认套件 |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.CustomDomain.Update(ctx, sandbox.UpdateCustomDomainRequest{
    DomainName:  domainName,
    Description: sandbox.Ptr("更新后的示例域名"),
})
if err != nil { return err }
if result.DomainName != nil && result.Description != nil {
    fmt.Println(*result.DomainName, *result.Description)
}
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

**实际输出**

```text
api.sandbox.example.com 更新后的示例域名
200 true
```

用创建时的通配符域名再次调用 `GetInfo`，读到了更新后的描述。

### CustomDomain.Delete

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `DomainName` | `string` | 必填 | 要删除的域名 |

**出参**

返回 `*sandbox.CustomDomainDeleteResult`。

| 出参字段 | Go 类型 | 返回情况 | 含义 |
| --- | --- | --- | --- |
| `Message` | `*string` | 可缺 | 结果说明 |
| `Code` | `*string` | 可缺 | 业务结果码 |
| `RequestID` | `*string` | 可缺 | 请求 ID |
| `ResponseMetadata.StatusCode` | `int` | 必返 | 本次 HTTP 响应的状态码 |
| `ResponseMetadata.RequestID` | `string` | 必返 | 此次响应的请求 ID。服务未提供时为空字符串 |
| `ResponseMetadata.Headers` | `http.Header` | 必返 | 可读的响应头 |
| `ResponseMetadata.EnvelopeFields` | `map[string]any` | 可缺 | 服务返回的额外公共响应信息 |
| `ExtraFields` | `map[string]any` | 可缺 | 正文中额外返回的字段 |

**调用**

```go
result, err := client.CustomDomain.Delete(ctx, sandbox.DeleteCustomDomainRequest{
    DomainName: domainName,
})
if err != nil { return err }
fmt.Println(result.ResponseMetadata.StatusCode, result.ResponseMetadata.RequestID != "")
```

本操作的业务成功码为字符串 `"200"`。服务在 HTTP 200 正文中返回其他非空字符串业务码时，会返回 `*sandbox.APIError`，可读取 `StatusCode`、`Code` 和 `RequestID`。

**实际输出**

```text
200 true
```

删除后再次查询该域名得到 HTTP 404 和 `NotFound`，随后查列表也找不到该域名。DNS 记录仍由域名持有者管理。

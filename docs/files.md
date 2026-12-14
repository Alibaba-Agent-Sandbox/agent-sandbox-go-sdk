# 读写文件和监听目录

文件方法中的路径指向沙箱。可直接传入文本或字节，或在本机打开文件后上传。读取时可选择文本、字节或流，监听目录可以获得文件变更事件。[取得沙箱实例](sandbox.md) · [挂载存储卷](volume.md)

**上传和下载**　[`Write`](#fileswrite)、[`WriteFiles`](#fileswritefiles)、[`Read`](#filesread)

**查询文件和目录**　[`Exists`](#filesexists)、[`GetInfo`](#filesgetinfo)、[`List`](#fileslist)、[`WatchDir`](#fileswatchdir)

**修改文件和目录**　[`MakeDir`](#filesmakedir)、[`Rename`](#filesrename)、[`Remove`](#filesremove)

[给外部客户端生成文件签名](data.md#为文件操作生成签名) · [目录监听句柄](#目录监听句柄) · [关闭读取流](#文件读取流) · [从本地文件和 Base64 准备内容](#从本地路径或-base64-取得内容)

示例中的 `ctx` 是调用的 `context.Context`，`sb` 是已连接实例。先为本次示例选择沙箱内的目录名和文件路径。

```go
dir := fmt.Sprintf("/tmp/sdk-files-%d", time.Now().UnixNano())
file := dir + "/payload"
```

先运行 [MakeDir](#filesmakedir) 创建目录，再运行 [Write](#fileswrite) 写入二进制文件 `payload` 和 [WriteFiles](#fileswritefiles) 的第一段示例写入文本文件 `a`、`b`。随后可读取文件和查询目录。移动和删除示例依次执行 [Rename](#filesrename)、[Remove](#filesremove)。

示例中的运行结果来自杭州 Linux 实例（envd 0.6.1）。进程 ID、临时目录名和事件顺序因每次运行而异。

## 上传本地文件

下面的 `sb` 是已连接到 envd 的实例。`localPath` 指向本机文件，`remotePath` 指向实例内有写权限的位置。`os.Open` 打开文件，上传完成后关闭。

```go
func uploadFile(ctx context.Context, sb *sandbox.Sandbox, localPath, remotePath string) (sandbox.WriteInfo, error) {
    f, err := os.Open(localPath)
    if err != nil { return sandbox.WriteInfo{}, err }
    defer f.Close()
    return sb.Files.Write(ctx, remotePath, f, nil)
}
```

`sb.Files.Write(ctx, remotePath, "report.pdf", nil)` 会写入文本 `report.pdf`。已有标准 Base64 内容时，可用 `sandbox.FileContent.FromBase64(encoded)` 解码后写入。

## 文件方法

<a id="文件"></a>

### Files.Read

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*ReadOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Gzip` | `bool` | 非必填 | `true` 接受 gzip 下载，`false` 请求 identity。服务也可能返回未压缩内容 |
| `opts.Format` | `ReadFormat` | 非必填 | 默认 `sandbox.ReadText`，从 `result.Text` 取文本。`sandbox.ReadBinary` 对应 `result.Bytes`，`sandbox.ReadStreaming` 对应读完后需要关闭的 `result.Stream`。 |
| `opts.StreamIdleTimeout` | `*time.Duration` | 非必填 | 流式读取时等待响应头或下一个数据块的时限 |

**出参**

`(ReadResult, error)`。按服务声明的字符集解码，默认 UTF-8。

**调用**

```go
value, err := sb.Files.Read(ctx, dir+"/a", nil)
if err != nil { return err }
fmt.Println(value.Text)
```

**示例输出**

```text
a
```

#### 读取字节

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*ReadOptions` | 非必填 | 可传 `nil`。字段见 [Files.Read](#filesread) |

**出参**

`(ReadResult, error)`。成功时返回完整文件内容。

**调用**

```go
value, err := sb.Files.Read(ctx, file, &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
fmt.Printf("% x\n", value.Bytes)
```

**示例输出**

```text
47 6f 00 ff 0d 0a
```

#### 流式读取

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*ReadOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Gzip` | `bool` | 非必填 | `true` 接受 gzip 下载，`false` 请求 identity。服务也可能返回未压缩内容 |
| `opts.StreamIdleTimeout` | `*time.Duration` | 非必填 | 等待响应头和每次读取的时限，默认 60 秒，指向 0 时关闭。`ctx` 的期限作用于整个下载 |

**出参**

`(ReadResult, error)`。读取完毕或提前结束时调用 `Close()`。

**调用**

```go
result, err := sb.Files.Read(ctx, file, &sandbox.ReadOptions{Format: sandbox.ReadStreaming, Gzip: true})
if err != nil { return err }
r := result.Stream
defer r.Close()
data, err := io.ReadAll(r)
if err != nil { return err }
fmt.Printf("% x\n", data)
```

**示例输出**

```text
47 6f 00 ff 0d 0a
```

### Files.Write

在部分 envd 0.6.1 实例上，直接覆盖 `/tmp` 下的同名文件会失败，原内容仍可读。遇到权限错误时，可在自己创建的子目录中写入并回读文件。

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `data` | `any` | 必填 | 文本 `string`、二进制 `[]byte` 或 `io.Reader`。字符串是文件内容，本地文件可用 `os.Open` 打开后传入 |
| `opts` | `*WriteOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.OctetStream` | `*bool` | 非必填 | 逐文件发送二进制。envd 0.5.7 起，传入 `io.Reader` 或开启 gzip 时默认启用，其他情况默认使用 multipart |
| `opts.Gzip` | `bool` | 非必填 | 使用 gzip 压缩上传。早于 envd 0.5.7 时使用未压缩的 multipart |
| `opts.Metadata` | `map[string]string` | 非必填 | 随内容上传的文件属性。设置非空属性要求 envd 0.6.2 或更高。批量上传时各文件使用同一份属性 |

**出参**

`(WriteInfo, error)`。文件创建或覆盖成功后返回以下字段。在内存中传入字符串或字节时，每个上传请求的默认时限为 60 秒。传入打开的 `io.Reader` 时，上传由 `ctx` 或 `HTTPClient.Timeout` 控制。[文件上传和时限](data.md#文件与目录)

| 出参字段 | Go 类型 | 含义 |
| --- | --- | --- |
| `Name` | `string` | 文件服务返回的文件名，保留空字符串 |
| `Path` | `string` | 文件服务返回的实例内路径，保留空字符串 |
| `Type` | `*FileType` | 上传回执中的 `"file"` 或数字 `1` 表示文件，`"dir"` 或数字 `2` 表示目录。类型缺失或无法识别时为 `nil` |
| `Metadata` | `map[string]string` | 文件属性，服务未提供时为 `nil` |

**调用**

```go
entry, err := sb.Files.Write(ctx, file, bytes.NewReader([]byte{'G', 'o', 0, 255, '\r', '\n'}), nil)
if err != nil { return err }
if entry.Type != nil { fmt.Println(entry.Name, entry.Path, *entry.Type) }
```

**实际输出**

```text
payload /tmp/<目录名>/payload file
```

### Files.WriteFiles

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `files` | `[]WriteEntry` | 必填 | 按顺序上传的文件 |
| `files[].Path` | `string` | 必填 | 实例内的目标路径 |
| `files[].Data` | `any` | 必填 | 文本 `string`、二进制 `[]byte` 或 `io.Reader`。字符串是文件内容，本地文件可用 `os.Open` 打开后传入 |
| `opts` | `*WriteOptions` | 非必填 | 可传 `nil`。字段见 [Files.Write](#fileswrite) |

**出参**

`([]WriteInfo, error)`。默认 multipart 可在一次请求中上传整批。使用 octet-stream 或一批 multipart 的路径含回车、换行时，按输入顺序逐文件请求，通过路径参数传递真实文件名。路径能否写入由实例文件服务决定。逐文件上传遇到错误时停止，返回此前已成功项的 `WriteInfo` 和本次错误。批量写入没有整批回滚，重传前请逐项读回核对。含 `io.Reader` 的请求由 `ctx` 或 `HTTPClient.Timeout` 控制。[上传选项和返回字段](#fileswrite)

**调用**

```go
entries, err := sb.Files.WriteFiles(ctx, []sandbox.WriteEntry{{Path: dir+"/a", Data: strings.NewReader("a")}, {Path: dir+"/b", Data: strings.NewReader("b")}}, nil)
if err != nil { return err }
for _, entry := range entries {
    if entry.Type != nil { fmt.Println(entry.Name, entry.Path, *entry.Type) }
}
```

**实际输出**

```text
a /tmp/<目录名>/a file
b /tmp/<目录名>/b file
```

批量路径包含回车或换行时，仍可用原路径读取文件。下面是在杭州同一台实例上的返回值。

```go
files := []sandbox.WriteEntry{
    {Path: "/tmp/sdk-cr\rname", Data: "first"},
    {Path: "/tmp/sdk-lf\nname", Data: []byte("second")},
}
rows, err := sb.Files.WriteFiles(ctx, files, &sandbox.WriteOptions{OctetStream: sandbox.Ptr(false)})
if err != nil { return err }
first, err := sb.Files.Read(ctx, files[0].Path, &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
second, err := sb.Files.Read(ctx, files[1].Path, &sandbox.ReadOptions{Format: sandbox.ReadBinary})
if err != nil { return err }
fmt.Println(len(rows), string(first.Bytes), string(second.Bytes))
```

```text
2 first second
```

### Files.List

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*ListOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Depth` | `Optional[uint32]` | 非必填 | 列举的目录层数，默认为一层。`sandbox.Some(uint32(0))` 或 `sandbox.Null[uint32]()` 均使用协议默认值 0，遍历范围由 envd 决定 |

**出参**

`([]EntryInfo, error)`。每项是一个文件、目录或符号链接。

| 出参字段 | Go 类型 | 含义 |
| --- | --- | --- |
| `Name` | `string` | 文件名 |
| `Path` | `string` | 实例内的完整路径 |
| `Type` | `*FileType` | 条目类型，可为 `nil` |
| `Metadata` | `map[string]string` | 文件属性，服务未提供时为 `nil` |
| `Size` | `int64` | 字节数 |
| `Mode` | `uint32` | 文件模式 |
| `Permissions` | `string` | 文件权限 |
| `Owner` | `string` | 所属用户 |
| `Group` | `string` | 所属组 |
| `ModifiedTime` | `time.Time` | 上次修改时间 |
| `SymlinkTarget` | `*string` | 符号链接指向的路径，可为 `nil` |

**调用**

```go
entries, err := sb.Files.List(ctx, dir, nil)
if err != nil { return err }
for _, entry := range entries { fmt.Println(entry.Name, entry.Size) }
```

**实际输出**

```text
a 1
b 1
payload 6
```

### Files.Exists

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(bool, error)`。路径存在时为 `true, nil`，未找到时为 `false, nil`。

**调用**

```go
value, err := sb.Files.Exists(ctx, file, nil)
if err != nil { return err }
fmt.Println(value)
```

**实际输出**

```text
true
```

### Files.GetInfo

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(EntryInfo, error)`。字段同 [Files.List](#fileslist) 中的单个条目。

**调用**

```go
entry, err := sb.Files.GetInfo(ctx, file, nil)
if err != nil { return err }
fmt.Printf("%s %d %04o %s\n", entry.Name, entry.Size, entry.Mode, entry.Permissions)
```

**实际输出**

```text
payload 6 0644 -rw-r--r--
```

### Files.Remove

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`error`。删除成功时为 `nil`。

**调用**

先用 [Rename](#filesrename) 将 `payload` 移到 `moved`。删除后，`sb.Files.Exists(ctx, dir+"/moved", nil)` 返回 `false, nil`。

```go
err := sb.Files.Remove(ctx, dir+"/moved", nil)
fmt.Println(err)
if err != nil { return err }
```

**实际输出**

```text
<nil>
```

### Files.Rename

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `oldPath` | `string` | 必填 | 实例内的原路径 |
| `newPath` | `string` | 必填 | 实例内的新路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(EntryInfo, error)`。`Name` 和 `Path` 是移动后的值。[完整字段](#fileslist)

**调用**

```go
entry, err := sb.Files.Rename(ctx, file, dir+"/moved", nil)
if err != nil { return err }
fmt.Println(entry.Name, entry.Path, entry.Size)
```

**实际输出**

```text
moved /tmp/<目录名>/moved 6
```

### Files.MakeDir

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*FileOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |

**出参**

`(bool, error)`。成功创建目录时为 `true`。服务报告目录已存在时为 `false`。envd 0.5.2 对已存在目录可能仍返回 `true`。

**调用**

```go
value, err := sb.Files.MakeDir(ctx, dir, nil)
if err != nil { return err }
fmt.Println(value)
```

**实际输出**

```text
true
```

### Files.WatchDir

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | 必填 | 调用上下文，控制取消和截止时间 |
| `path` | `string` | 必填 | 实例内的路径 |
| `opts` | `*WatchOptions` | 非必填 | 传 `nil` 使用默认设置 |
| `opts.User` | `*string` | 非必填 | 执行操作的实例内用户 |
| `opts.Recursive` | `bool` | 非必填 | 是否同时监听子目录，启用时要求 envd 0.1.4 或更高 |
| `opts.IncludeEntry` | `bool` | 非必填 | 是否返回条目详情，启用时要求 envd 0.6.3 或更高 |
| `opts.AllowNetworkMounts` | `bool` | 非必填 | 是否监听网络挂载，启用时要求 envd 0.6.4 或更高 |
| `opts.OnEvent` | `func(FilesystemEvent) error` | 非必填 | 提供时接收事件推送，省略时调用 GetNewEvents 轮询 |
| `opts.OnExit` | `func(error)` | 非必填 | 收到 OnEvent 流的结束或错误 |
| `opts.Timeout` | `*time.Duration` | 非必填 | 事件推送流的生命周期 |
| `opts.RequestTimeout` | `*time.Duration` | 非必填 | 轮询监听的创建期限或等待推送流首个确认的期限 |

**出参**

`(*WatchHandle, error)`。用 `GetNewEvents(ctx)` 读取事件，用 `Stop(ctx)` 停止监听。[目录事件](#watchhandle)

**调用**

写入文件后，通过 `w.GetNewEvents(ctx)` 读取新事件。

```go
w, err := sb.Files.WatchDir(ctx, dir, nil)
if err != nil { return err }
defer w.Stop(ctx)
fmt.Printf("%T\n", w)
```

**实际输出**

```text
*sandbox.WatchHandle
```

## 句柄和本地方法

<a id="watchhandle"></a>

### 目录监听句柄

`Files.WatchDir` 返回 `*sandbox.WatchHandle`，用于轮询目录事件。

#### WatchHandle.Stop

**调用**　`err := watch.Stop(ctx)`

**出参**　`error`。上例释放监听器后返回 `nil`。轮询模式每次调用都请求服务移除监听器，重复调用可能收到服务错误。

#### WatchHandle.GetNewEvents

**调用**　`events, err := watch.GetNewEvents(ctx)`

**出参**　`([]FilesystemEvent, error)`。上例写文件后，读到一项 `Name="payload"`、`Type="write"`、`Entry=nil`。每项有 `Name string`、`Type string` 和 `Entry *EntryInfo`。事件类型为 `create`、`write`、`remove`、`rename`、`chmod`。

传入 `WatchOptions.OnEvent` 后，SDK 按到达次序把事件送入回调。`OnExit(error)` 收到结束状态或首个错误。`RequestTimeout` 控制首次确认，`Timeout` 控制流时长。调用 `Stop(ctx)` 结束监听。

```go
events := make(chan sandbox.FilesystemEvent, 1)
watch, err := sb.Files.WatchDir(ctx, dir, &sandbox.WatchOptions{
    OnEvent: func(e sandbox.FilesystemEvent) error {
        select { case events <- e: return nil; case <-ctx.Done(): return ctx.Err() }
    },
})
if err != nil { return err }
defer watch.Stop(ctx)
if _, err := sb.Files.Write(ctx, dir+"/push", "push", nil); err != nil { return err }
select {
case e := <-events: fmt.Println(e.Name, e.Type)
case <-ctx.Done(): return ctx.Err()
}
```

<a id="filestreamreader"></a>

### 文件读取流

#### io.ReadCloser.Close

`ReadResult.Stream` 的类型为 `io.ReadCloser`。对于 [Files.Read](#filesread) 示例中的六字节文件，`data, err := io.ReadAll(r)` 得到 `47 6f 00 ff 0d 0a` 和 `nil`。读取完成后调用 `err = r.Close()` 释放连接，正常关闭返回 `nil`。`ctx` 的期限限制整个下载，`ReadOptions.StreamIdleTimeout` 限制等待响应头和每次读取的时间。

### 上传回执

#### sandbox.WriteInfoFromMap

**入参**　`payload`（必填，`map[string]any`）为文件上传回执。请提供字符串 `name`、`path`，可带 `type`（`"file"` 或 `"dir"`）和 `metadata`。

**出参**　`(WriteInfo, error)`。

`sandbox.WriteInfoFromMap` 将已有上传响应解析成 `WriteInfo`。正常的单个、批量文件写入均已返回类型化结果。

```go
row, err := sandbox.WriteInfoFromMap(map[string]any{"name": "a", "path": "/a", "type": "file"})
if err != nil { return err }
fmt.Println(row.Name, row.Path)
```

### 从本地路径或 Base64 取得内容

#### FileContent.FromPath

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | 本机文件路径。 |
| `encoding` | `string`、`encoding.Encoding` 或 `nil` | 非必填 | 文本编码名称或 Go 解码器。UTF-8 可传 `"utf-8"` 或 `"cp65001"`，UTF-7 可传 `"utf-7"`。 |

**出参**　`(any, error)`。省略编码或传 `nil` 时返回 `[]byte`，指定编码时返回 `string`。读取或解码失败时返回错误。

**调用**　示例的本地文件包含 UTF-8 编码的“你好”，末尾没有换行。

```go
raw, err := sandbox.FileContent.FromPath(localPath)
if err != nil { return err }
text, err := sandbox.FileContent.FromPath(localPath, "cp65001")
if err != nil { return err }
fmt.Printf("% x\n%s\n", raw, text)
```

**实际输出**

```text
e4 bd a0 e5 a5 bd
你好
```

#### FileContent.FromBase64

**入参**

| 入参 | Go 类型 | 填写条件 | 含义和取值 |
| --- | --- | --- | --- |
| `value` | `string` 或 `[]byte` | 必填 | 标准 Base64 内容，填充须正确。空白和换行会导致解码错误。 |
| `encoding` | `string`、`encoding.Encoding` 或 `nil` | 非必填 | Base64 解码后使用的文本编码名称或 Go 解码器。UTF-8 可传 `"utf-8"` 或 `"cp65001"`，UTF-7 可传 `"utf-7"`。 |

**出参**　`(any, error)`。省略编码或传 `nil` 时返回原始 `[]byte`，指定编码时返回解码后的 `string`。Base64 或文本解码失败时返回错误。

**调用**

```go
raw, err := sandbox.FileContent.FromBase64("5L2g5aW9")
if err != nil { return err }
text, err := sandbox.FileContent.FromBase64([]byte("5L2g5aW9"), "cp65001")
if err != nil { return err }
fmt.Printf("% x\n%s\n", raw, text)
```

**实际输出**

```text
e4 bd a0 e5 a5 bd
你好
```

将返回的字节或文本传给 `sb.Files.Write(ctx, remotePath, content, nil)` 可上传到实例。直接传给 `Files.Write` 的字符串会作为文件正文写入。

#### FileContent.Open

**入参**　`path string` 是本机路径。

**出参**　`(*os.File, error)`。上传结束后用 `Close` 释放本地文件。

```go
f, err := sandbox.FileContent.Open(localPath)
if err != nil { return err }
defer f.Close()
_, err = sb.Files.Write(ctx, remotePath, f, nil)
return err
```

### 文件详情与就绪命令

`sandbox.EntryInfoFromMap(payload)` 从文件详情创建 `EntryInfo`。map 包括 `name`、`path`、`type`、`size`、`mode`、`permissions`、`owner`、`group`、`modified_time` 和可选的 `metadata`、`symlink_target`。时间可用 time.Time 或 RFC 3339 字符串，也接受 JSON 的 `modifiedTime`、`symlinkTarget`。上传回执使用 `sandbox.WriteInfoFromMap`。用 `ReadyCmd.GetCmd()` 取得[模板就绪命令](template.md#模板构建配方)。

```go
entry, err := sandbox.EntryInfoFromMap(map[string]any{"name":"a", "path":"/a", "type":"file", "size":3, "mode":420,
    "permissions":"rw-r--r--", "owner":"user", "group":"user", "modified_time":"2026-12-11T12:00:00Z"})
if err != nil { return err }
fmt.Println(entry.Size, sandbox.ReadyCmd("test -f /a").GetCmd())
```

输出为 `3 test -f /a`。

# 在 Sandbox 中使用 Git

使用已经连接的 Sandbox 和已安装 Git 的镜像。Git 在实例内读写工作区和配置。访问网络仓库还需要到目标主机的网络连通性与仓库权限。

## 通用调用选项

从 `sb.Git` 调用。每个方法首个参数为 `context.Context`，最后一个参数为可选配置指针。可传 `nil` 使用默认值。专用配置中嵌入 `GitOptions`，可提供以下五个字段。

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `Envs` | `map[string]string` | 非必填 | 附加进程环境变量。缺省设置 GIT_TERMINAL_PROMPT=0，可显式覆盖。 |
| `User` | `*string` | 非必填 | 在 Sandbox 内执行命令的系统用户。 |
| `Cwd` | `*string` | 非必填 | 命令起始目录。在给定仓库 path 时，Git 还会切换到该仓库。 |
| `Timeout` | `*time.Duration` | 非必填 | 命令流时限。nil 或指向零值时仅受 ctx 的时限约束。 |
| `RequestTimeout` | `*time.Duration` | 非必填 | 等待命令连接首事件的时限。 |

示例使用已有实例，`repo` 是工作仓库目录，`remote` 是另一个可写的裸仓库，`dest` 是新目录，`filename` 是工作区中的文件，`label` 是要写入并回读的配置值。示例分支 `branch` 取 `feature/quote'branch`。首次推送前需要已有提交。

普通命令成功时返回 `sandbox.CommandResult` 和 `nil`。结果包括 `Stdout`、`Stderr`、`ExitCode` 和可空的 `Error`。可通过 `errors.As` 读取 `*sandbox.CommandExitError`，通过 `errors.Is` 判断 `ErrGitAuthentication` 或 `ErrGitUpstream`。示例在可返回 `error` 的函数内执行。

## Git.Init

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `Bare` | `bool` | 非必填 | 创建裸仓库。 默认值为 `false`。 |
| `InitialBranch` | `string` | 非必填 | 新仓库的初始分支名。 |

可选配置为 `*sandbox.GitInitOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.Init(ctx, repo, &sandbox.GitInitOptions{InitialBranch: "main"})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.ConfigureUser

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `name` | `string` | 必填 | 提交者姓名。 |
| `email` | `string` | 必填 | 提交者邮箱。 |
| `Scope` | `string` | 非必填 | 配置范围，取 global、local 或 system。选 local 时须填写 path。 默认值为 `'global'`。 |
| `Path` | `string` | 非必填 | local 配置范围使用的仓库目录。 |

可选配置为 `*sandbox.GitConfigOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.ConfigureUser(ctx, "SDK Fixture", "sdk@example.invalid", &sandbox.GitConfigOptions{Scope: "local", Path: repo})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.SetConfig

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `key` | `string` | 必填 | Git 配置键。 |
| `value` | `string` | 必填 | 写入的配置值。 |
| `Scope` | `string` | 非必填 | 配置范围，取 global、local 或 system。选 local 时须填写 path。 默认值为 `'global'`。 |
| `Path` | `string` | 非必填 | local 配置范围使用的仓库目录。 |

可选配置为 `*sandbox.GitConfigOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.SetConfig(ctx, "sdk.label", label, &sandbox.GitConfigOptions{Scope: "local", Path: repo})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.GetConfig

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `key` | `string` | 必填 | Git 配置键。 |
| `Scope` | `string` | 非必填 | 配置范围，取 global、local 或 system。选 local 时须填写 path。 默认值为 `'global'`。 |
| `Path` | `string` | 非必填 | local 配置范围使用的仓库目录。 |

可选配置为 `*sandbox.GitConfigOptions`，包括五个通用字段。

**出参**

返回 `*string`。没有值或值为空时为 `nil`。

```go
value, err := sb.Git.GetConfig(ctx, "sdk.label", &sandbox.GitConfigOptions{Scope: "local", Path: repo})
if err != nil { return err }
if value != nil { fmt.Println(*value == label) }
```

实际输出为 `true`。

## Git.Status

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |

可选配置为 `*sandbox.GitOptions`，包括五个通用字段。

**出参**

返回 `sandbox.GitStatus`。分支字段为 `CurrentBranch`、`Upstream`、`Ahead`、`Behind` 和 `Detached`。`FileStatus` 列出每项的 `Name`、`Status`、`IndexStatus`、`WorkingTreeStatus`、`Staged`、`RenamedFrom`。用 `IsClean()`、`HasChanges()`、`HasStaged()`、`HasUntracked()`、`HasConflicts()` 判断状态。`TotalCount()`、`StagedCount()`、`UnstagedCount()`、`UntrackedCount()`、`ConflictCount()` 返回对应计数。

```go
status, err := sb.Git.Status(ctx, repo, nil)
if err != nil { return err }
fmt.Println(status.HasUntracked())
```

实际输出为 `true`。

## Git.Add

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `Files` | `[]string` | 非必填 | 要暂存的路径列表。省略或空列表时由 all 决定范围。 |
| `All` | `*bool` | 非必填 | 未指定文件时是否暂存全部变更。false 时暂存当前目录。 默认值为 `true`。 |

可选配置为 `*sandbox.GitAddOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.Add(ctx, repo, &sandbox.GitAddOptions{Files: []string{filename}})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.Commit

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `message` | `string` | 必填 | 提交消息。 |
| `AuthorName` | `string` | 非必填 | 仅对本次提交生效的提交者姓名。 |
| `AuthorEmail` | `string` | 非必填 | 仅对本次提交生效的提交者邮箱。 |
| `AllowEmpty` | `bool` | 非必填 | 允许没有文件更改的提交。 默认值为 `false`。 |

可选配置为 `*sandbox.GitCommitOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.Commit(ctx, repo, "first", &sandbox.GitCommitOptions{AuthorName: "Guest", AuthorEmail: "guest@example.invalid"})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.CreateBranch

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `branch` | `string` | 必填 | 分支名。 |

可选配置为 `*sandbox.GitOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.CreateBranch(ctx, repo, branch, nil)
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.Branches

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |

可选配置为 `*sandbox.GitOptions`，包括五个通用字段。

**出参**

返回 `sandbox.GitBranches`。`Branches` 是本地分支列表，`CurrentBranch` 指向当前分支名，Git 未标记当前项时为 `nil`。在分离 HEAD 时，Git 可返回形如 `(HEAD detached at …)` 的当前项。

```go
branches, err := sb.Git.Branches(ctx, repo, nil)
if err != nil { return err }
if branches.CurrentBranch != nil { fmt.Println(*branches.CurrentBranch) }
```

实际输出为 `feature/quote'branch`。

## Git.CheckoutBranch

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `branch` | `string` | 必填 | 分支名。 |

可选配置为 `*sandbox.GitOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.CheckoutBranch(ctx, repo, "main", nil)
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.DeleteBranch

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `branch` | `string` | 必填 | 分支名。 |
| `Force` | `bool` | 非必填 | 强制删除分支。 默认值为 `false`。 |

可选配置为 `*sandbox.GitDeleteBranchOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.DeleteBranch(ctx, repo, branch, &sandbox.GitDeleteBranchOptions{Force: true})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.Reset

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `Mode` | `string` | 非必填 | 接受 soft、mixed、hard、merge、keep。 |
| `Target` | `string` | 非必填 | 提交、分支或其他 Git 引用。 |
| `Paths` | `[]string` | 非必填 | 本次操作的文件路径列表。 |

可选配置为 `*sandbox.GitResetOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.Reset(ctx, repo, &sandbox.GitResetOptions{Mode: "mixed", Target: "HEAD", Paths: []string{filename}})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.Restore

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `paths` | `[]string` | 必填 | 本次操作的文件路径列表。至少传入一个路径。 |
| `Staged` | `*bool` | 非必填 | 是否还原暂存区。 |
| `Worktree` | `*bool` | 非必填 | 是否还原工作区。两项均省略时还原工作区，同时为 false 会报错。 |
| `Source` | `string` | 非必填 | 提供恢复内容的 Git 引用。 |

可选配置为 `*sandbox.GitRestoreOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
no, yes := false, true
result, err := sb.Git.Restore(ctx, repo, []string{filename}, &sandbox.GitRestoreOptions{Staged: &no, Worktree: &yes, Source: "HEAD"})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.RemoteAdd

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `name` | `string` | 必填 | 远端仓库名称。 |
| `urlString` | `string` | 必填 | 远端 Git URL，也可使用 Sandbox 内可读的本地仓库路径。 |
| `Fetch` | `bool` | 非必填 | 添加远端时拉取其引用。 默认值为 `false`。 |
| `Overwrite` | `bool` | 非必填 | 同名远端已存在时替换地址。 默认值为 `false`。 |

可选配置为 `*sandbox.GitRemoteAddOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.RemoteAdd(ctx, repo, "origin", remote, &sandbox.GitRemoteAddOptions{Fetch: true, Overwrite: true})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.RemoteGet

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `name` | `string` | 必填 | 远端仓库名称。 |

可选配置为 `*sandbox.GitOptions`，包括五个通用字段。

**出参**

返回 `*string`。没有该远端时为 `nil`。

```go
address, err := sb.Git.RemoteGet(ctx, repo, "origin", nil)
if err != nil { return err }
if address != nil { fmt.Println(*address == remote) }
```

实际输出为 `true`。

## Git.Push

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `Remote` | `string` | 非必填 | 远端名称。显式 HTTP 用户名和密码配合省略 remote 时，仓库内须恰有一个远端。 |
| `Branch` | `string` | 非必填 | 分支名。 |
| `SetUpstream` | `*bool` | 非必填 | 推送到指定远端时设置当前分支的跟踪关系。 默认值为 `true`。 |
| `Username` | `string` | 非必填 | HTTP(S) 远端仓库的用户名。 |
| `Password` | `string` | 非必填 | 该用户的密码或访问令牌。传入此项时必须同时提供用户名。 |

可选配置为 `*sandbox.GitPushOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
yes := true
result, err := sb.Git.Push(ctx, repo, &sandbox.GitPushOptions{Remote: "origin", Branch: "main", SetUpstream: &yes})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.Clone

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `urlString` | `string` | 必填 | 远端 Git URL，也可使用 Sandbox 内可读的本地仓库路径。 |
| `Path` | `string` | 非必填 | 克隆到的实例目录。省略时使用 Git 根据 URL 取得的目录名。 |
| `Branch` | `string` | 非必填 | 克隆并检出该分支。 |
| `Depth` | `int` | 非必填 | 浅克隆的深度。 |
| `Username` | `string` | 非必填 | HTTP(S) 远端仓库的用户名。 |
| `Password` | `string` | 非必填 | 该用户的密码或访问令牌。传入此项时必须同时提供用户名。 |
| `DangerouslyStoreCredentials` | `bool` | 非必填 | 允许将 HTTP(S) 凭据存入克隆仓库的 origin URL。该仓库的其他读者能取得凭据。 默认值为 `false`。 |

可选配置为 `*sandbox.GitCloneOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.Clone(ctx, remote, &sandbox.GitCloneOptions{Path: dest, Branch: "main", Depth: 1})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.Pull

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `path` | `string` | 必填 | Sandbox 内的仓库目录。 |
| `Remote` | `string` | 非必填 | 远端名称。显式 HTTP 用户名和密码配合省略 remote 时，仓库内须恰有一个远端。 |
| `Branch` | `string` | 非必填 | 分支名。 |
| `Username` | `string` | 非必填 | HTTP(S) 远端仓库的用户名。 |
| `Password` | `string` | 非必填 | 该用户的密码或访问令牌。传入此项时必须同时提供用户名。 |

可选配置为 `*sandbox.GitPullOptions`，包括五个通用字段。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.Pull(ctx, dest, nil)
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

## Git.DangerouslyAuthenticate

**入参**

| 参数 | 类型 | 填写条件 | 含义 |
| --- | --- | --- | --- |
| `username` | `string` | 必填 | HTTP(S) 远端仓库的用户名。 |
| `password` | `string` | 必填 | 该用户的密码或访问令牌。传入此项时必须同时提供用户名。 |
| `Host` | `string` | 非必填 | Git 服务器的主机名，可带端口。 默认值为 `'github.com'`。 |
| `Protocol` | `string` | 非必填 | 凭据适用的协议。 默认值为 `'https'`。 |

可选配置为 `*sandbox.GitAuthenticateOptions`，包括五个通用字段。 此操作会将凭据持久化到实例用户的 Git 凭据存储。

**出参**

返回 `sandbox.CommandResult` 和 `error`。

```go
result, err := sb.Git.DangerouslyAuthenticate(ctx, gitUser, gitToken, &sandbox.GitAuthenticateOptions{Host: gitHost, Protocol: "https"})
if err != nil { return err }
fmt.Println(result.ExitCode)
```

实际输出为 `0`。

# 代码库关注点

**分析日期:** 2026-06-06

## 技术债务

### 1. 大量 panic 使用替代错误返回

**问题:** 项目中多处使用 `panic` 处理错误，而非返回 `error`，这在 CLI 工具中不友好。

**文件:**
- `internal/handler/request.go:45` - `panic("get config path error: " + err.Error())`
- `internal/config/credential.go:14` - `panic("config.dataDir is empty")`
- `internal/config/bdpan-cli.go:17` - `panic("config is nil, please call config.Init() first")`
- `internal/config/access.go:38` - `panic("config.dataDir is empty")`
- `internal/terminal/task.go:80` - `panic("unkown type")` （拼写错误）
- `internal/terminal/task.go:94` - `panic("unkown status")` （拼写错误）
- `internal/model/init.go:53,63,69,92` - 数据库初始化全部 panic
- `internal/tasker/downloader.go:58,85` - `panic(err)`
- `cmd/initial/initApp.go:30` - `panic("init config error: " + errConfig.Error())`

**影响:** 用户看到的是 stack trace 而非友好错误信息，降低用户体验。

**修复方案:** 将 `panic` 改为 `return error`，在最顶层（cmd 层）统一处理错误并打印友好信息。

### 2. 日志输出混乱

**问题:** 项目同时使用 `fmt.Printf`、`logger.Printf`、`logger.Infof`、`logger.Errorf` 输出信息，缺乏统一规范。

**文件:**
- `internal/handler/file.go` - 大量 `fmt.Printf` 和 `logger.Printf` 混用（约 30 处）
- `internal/logger/logger.go:31` - logger 内部也用 `fmt.Printf`
- `internal/handler/auth.go:149,156,157` - 使用 `fmt.Printf` 输出登录信息

**影响:**
- 日志分散在 stdout 和日志文件中，难以追踪
- 用户可见信息和调试日志混淆
- `--verbose` 参数控制范围不明确

**修复方案:** 建立日志分层规范：
- 用户可见信息：统一使用 `fmt.Println` 或专门的 output 函数
- 调试信息：统一使用 `logger.Debugf`
- 错误信息：统一使用 `logger.Errorf` + 返回 error

### 3. 代码重复（config 初始化路径）

**问题:** `internal/config/config.go` 中存在多个功能重叠的初始化函数。

**文件:** `internal/config/config.go`
- `Init(configFile string)` - 第 41 行
- `InitConfig(configFile string)` - 第 104 行
- `InitConfigByCode()` - 第 135 行
- `FormatConfig(config *Config)` - 第 149 行
- `ReInitConfig()` - 第 163 行

**影响:** 维护困难，不清楚哪个函数在何时被调用，容易引入不一致。

**修复方案:** 统一为单一初始化入口，使用 functional options 模式配置不同场景。

### 4. 已废弃 API 使用

**问题:** 使用了 Go 1.16 后已废弃的 `io/ioutil` 包。

**文件:** `internal/terminal/fileContent.go:6,44`
```go
import "io/ioutil"
content, err := ioutil.ReadFile(filePath)
```

**影响:** 虽然功能正常，但不符合 Go 最佳实践。

**修复方案:** 替换为 `os.ReadFile`。

### 5. TODO 注释未清理

**问题:** 多处 TODO 注释表明有未完成的清理工作。

**文件:**
- `internal/terminal/filelist.go:242` - `// TODO: 更新帮助文档`
- `internal/terminal/bdpan.go:266` - `// TODO: 已经在 fileListModel 渲染之前设置光标，理论上可以删除这里的设置`
- `internal/terminal/bdpan.go:522` - `// TODO: 可以删除的地方`
- `internal/terminal/input.go:128` - `// TODO: 更新帮助文档`
- `internal/terminal/fileContent.go:153` - `// TODO: 更新帮助文档`

**影响:** 代码冗余，可能包含死代码。

**修复方案:** 逐一评估并清理，确认可删除的直接删除。

### 6. go.mod 中注释掉的 replace 指令

**问题:** `go.mod` 底部有 4 个注释掉的 replace 指令，指向开发者本地路径。

**文件:** `go.mod:130-136`
```
// replace github.com/wxnacy/go-bdpan => ../go-bdpan
// replace github.com/wxnacy/dler => /Users/wxnacy/Documents/Projects/wxnacy/dler
// replace github.com/wxnacy/go-tools => /Users/wxnacy/Documents/Projects/wxnacy/gotool
// replace github.com/wxnacy/go-tasker => /Users/wxnacy/Documents/Projects/wxnacy/go-tasker
```

**影响:** 本地开发便利性注释，但不应出现在提交中。

**修复方案:** 删除这些注释，使用 `go.work` 或环境变量管理本地开发依赖。

## 安全考虑

### 7. Access Token 明文存储

**问题:** 百度网盘 access token 和 refresh token 以明文 JSON 存储在文件系统。

**文件:**
- `internal/config/access.go:44-53` - `SaveAccess` 函数直接写入明文 JSON
- `internal/config/credential.go:53-63` - `SaveCredential` 函数直接写入明文 JSON

**存储路径:**
- `~/.local/share/bdpan/access.json`
- `~/.local/share/bdpan/credential.json`

**影响:** 任何有文件读取权限的程序都可以获取用户的百度网盘凭证。

**修复方案:**
- 短期：设置文件权限为 `0600`（当前是 `0644`）
- 长期：使用系统 keychain（macOS Keychain、Linux Secret Service）存储敏感信息

### 8. SQLite 并发安全性

**问题:** 使用 `check_same_thread=false` 绕过 SQLite 的线程安全检查。

**文件:** `internal/config/config.go:199`
```go
return filepath.Join(Get().DataDir, "bdpan.db?...&check_same_thread=false")
```

**影响:** 在并发写入场景下可能出现数据损坏，尽管使用了 WAL 模式缓解。

**修复方案:** 确保所有写操作通过事务串行化，或考虑使用更合适的数据库。

## 架构问题

### 9. 单例模式过度使用

**问题:** 多个 handler 使用全局单例模式，缺乏依赖注入。

**文件:**
- `internal/handler/auth.go:19` - `var authHandler *AuthHandler`
- `internal/handler/file.go:31` - `var fileHandler *FileHandler`
- `internal/handler/request.go:14` - `var request *Request`
- `internal/model/init.go:23-26` - `var db *gorm.DB; var once1 sync.Once`

**影响:**
- 难以进行单元测试（无法 mock）
- 状态管理不清晰
- 初始化顺序依赖

**修复方案:** 使用依赖注入（如 wire）或接口抽象。

### 10. 巨型文件

**问题:** `internal/handler/file.go` 和 `internal/terminal/bdpan.go` 文件过大。

**文件:**
- `internal/terminal/bdpan.go` - 1595 行
- `internal/handler/file.go` - 1096 行

**影响:**
- 代码难以导航和理解
- 单一职责原则违反
- 合并冲突风险高

**修复方案:** 按功能拆分：
- `handler/file.go` -> `handler/download.go`、`handler/upload.go`、`handler/refresh.go`
- `terminal/bdpan.go` -> `terminal/model.go`、`terminal/update.go`、`terminal/view.go`

### 11. 测试覆盖率极低

**问题:** 整个项目只有 2 个测试文件。

**文件:**
- `internal/config/config_test.go`
- `internal/qrcode/qrcode_test.go`

**缺失测试的关键模块:**
- `internal/handler/` - 核心业务逻辑无测试
- `internal/terminal/` - UI 逻辑无测试
- `internal/downloader/` - 下载逻辑无测试
- `internal/taskstore/` - 任务管理无测试
- `internal/model/` - 数据层无测试

**影响:** 无法保证代码质量，重构风险高。

**修复方案:** 优先为核心业务逻辑（handler、taskstore）添加单元测试。

## 依赖风险

### 12. 作者自维护依赖过多

**问题:** 项目依赖多个作者自维护的库，存在维护风险。

**依赖列表:**
- `github.com/wxnacy/bdpan` - 百度网盘 SDK
- `github.com/wxnacy/go-bdpan` - 另一个百度网盘 SDK
- `github.com/wxnacy/dler/godler` - 下载器
- `github.com/wxnacy/go-tools` - 工具库
- `github.com/wxnacy/go-tasker` - 任务管理
- `github.com/wxnacy/go-pretty` - 格式化输出
- `github.com/wxnacy/gotool` - 另一个工具库

**影响:** 如果作者停止维护，项目可能无法获取安全更新。

**修复方案:**
- 评估是否可以合并 `bdpan` 和 `go-bdpan`
- 考虑将关键功能内联或寻找替代方案

### 13. CGO 依赖

**问题:** 使用 `mattn/go-sqlite3` 需要 CGO，增加了构建复杂度。

**文件:** `go.mod` 中的 `github.com/mattn/go-sqlite3 v1.14.22`

**影响:**
- 交叉编译困难（虽然 goreleaser 配置了 `CGO_ENABLED=0`）
- 需要 C 编译器

**修复方案:** 考虑使用纯 Go 的 SQLite 实现（如 `modernc.org/sqlite`）。

## 拼写错误

### 14. 代码中的拼写错误

**文件:**
- `internal/terminal/task.go:80` - `"unkown type"` 应为 `"unknown type"`
- `internal/terminal/task.go:94` - `"unkown status"` 应为 `"unknown status"`
- `internal/handler/auth.go:340` - `getCredentialByInut` 应为 `getCredentialByInput`

**修复方案:** 直接修正拼写。

## 性能考虑

### 15. 文件列表缓存策略

**问题:** 文件列表缓存策略简单，可能导致数据不一致。

**文件:** `internal/handler/file.go:72-84`
```go
func (h *FileHandler) GetFilesFromDBOrReal(dir string, page int) ([]*model.File, error) {
    files := model.FindFilesByDir(dir, page)
    if len(files) == 0 {
        files, err = h.GetFiles(dir, page)
        // ...
    }
    return files, nil
}
```

**影响:** 只在缓存为空时才从 API 获取，用户可能看到过期数据。

**修复方案:** 增加缓存过期时间或提供强制刷新选项。

### 16. 批量操作未使用事务

**问题:** 批量数据库操作未使用事务包装。

**文件:** `internal/handler/file.go:66-69`
```go
for _, v := range files {
    model.Save(v)
}
```

**影响:** 性能差（多次 IO），且中途失败会导致数据不一致。

**修复方案:** 使用 `db.CreateInBatches` 或事务包装。

---

*关注点审计: 2026-06-06*

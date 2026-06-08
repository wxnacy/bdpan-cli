# Phase 3: 测试覆盖提升 - Research

**Researched:** 2026-06-07
**Domain:** Go 单元测试、testify 框架、表驱动测试、GitHub Actions CI
**Confidence:** HIGH

## Summary

本阶段为 handler、model、taskstore 三个核心包添加单元测试。当前项目仅有 2 个测试文件（config_test.go、qrcode_test.go），测试覆盖率极低。核心挑战在于 handler 包大量直接调用外部 SDK（go-bdpan）和全局单例（FileHandler/AuthHandler），需要通过接口抽象+依赖注入实现 mock 能力。

model 和 taskstore 包通过全局 `db` 变量访问 SQLite，需要提供测试专用的数据库初始化函数。所有外部 API 调用（网络层）需要 mock，文件系统操作使用 `t.TempDir()` 临时目录，数据库使用真实 SQLite 测试文件。

testify v1.10.0 已在 go.sum 中作为间接依赖存在，需要提升为直接依赖。GitHub Actions CI 需要新建 test.yml，配置 CGO_ENABLED=1 和 ubuntu-latest。

**Primary recommendation:** 先定义接口并小幅重构 handler 依赖注入，再逐层添加表驱动测试，最后配置 CI。

## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** 使用 testify/mock 框架进行 mock，引入第三方依赖以获得更丰富的 mock 能力
- **D-02:** 外部 API（百度网盘）使用 mock，数据库使用真实 SQLite（测试专用临时数据库文件），不污染正式数据
- **D-03:** 为外部依赖定义接口（如 FileService、AuthService），在 handler 中通过接口调用，测试时注入 mock 实现（接口抽象 + 依赖注入）
- **D-04:** 只 mock 网络层（API 调用、HTTP 请求），文件系统操作使用 t.TempDir() 临时目录
- **D-05:** 测试顺序：handler → model → taskstore，先测最核心的业务逻辑层
- **D-06:** handler 包覆盖率目标 70%+，全面覆盖所有公开函数
- **D-07:** 先为现有代码写测试，Phase 4 重构时更新测试（测试驱动重构）
- **D-08:** 只测核心三层（handler、model、taskstore），cmd/ 层和 terminal/ 层暂不测试
- **D-09:** 全面采用表驱动测试模式，多场景测试函数必须使用表驱动
- **D-10:** 使用 testify/require 进行断言，与 testify/mock 保持依赖一致性
- **D-11:** 每个测试用例使用 t.Run() 独立运行子测试，清晰定位失败场景
- **D-12:** 正常场景和错误场景放在同一个表中，通过 expectedErr 字段区分
- **D-13:** 使用 GitHub Actions，与项目已有的 release.yml 保持一致
- **D-14:** 在 push 和 pull_request 事件时触发测试
- **D-15:** CI 环境使用 CGO_ENABLED=1（go-sqlite3 需要 CGO），在 ubuntu-latest 上运行
- **D-16:** CI 中生成覆盖率报告并输出到日志，不强制覆盖率阈值

### Claude's Discretion

- **D-10:** 表驱动测试使用 testify/require 断言 — Claude 决定，因为已引入 testify/mock 依赖，保持一致性
- **D-12:** 正常和错误场景统一在一个表中 — Claude 决定，符合 Go 社区惯例
- **D-14:** push + PR 触发 — Claude 决定，这是 Go 项目标准实践
- **D-15:** CGO_ENABLED=1 — Claude 决定，项目已依赖 go-sqlite3，不需要改变 SQLite 实现

### Deferred Ideas (OUT OF SCOPE)

None — discussion stayed within phase scope

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| TEST-01 | 为 internal/handler 添加单元测试（目标覆盖率 > 50%） | 接口抽象+依赖注入方案，FileService/AuthService 接口定义，testify/mock 使用模式 |
| TEST-02 | 为 internal/taskstore 添加单元测试 | 真实 SQLite 测试数据库方案，BuildIdentitySHA1 纯函数测试，ClaimOrCreate 事务测试 |
| TEST-03 | 为 internal/model 添加单元测试 | 测试专用 DB 初始化函数，GORM AutoMigrate 测试，CRUD 操作测试 |
| TEST-04 | 添加表驱动测试模式 | Go 社区标准表驱动测试模式，t.Run() 子测试，testify/require 断言 |
| TEST-05 | 配置 CI/CD 自动测试 | GitHub Actions test.yml 配置，CGO_ENABLED=1，覆盖率报告 |
</phase_requirements>

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| handler 单元测试 | internal/handler/ | internal/handler/testdata/ | handler 是业务编排层，需要 mock 外部依赖 |
| model 单元测试 | internal/model/ | — | model 直接操作 SQLite，使用真实测试 DB |
| taskstore 单元测试 | internal/taskstore/ | internal/model/ | taskstore 依赖 model.GetDB()，共享测试 DB |
| 接口定义 | internal/handler/ | — | 接口定义在 handler 包内，与使用方同包 |
| CI 配置 | .github/workflows/ | — | 独立的 test.yml 工作流 |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/stretchr/testify | v1.10.0 (go.sum) → v1.11.1 (latest) | 断言 + mock 框架 | Go 社区最流行的测试框架，已在 go.sum 中 |
| testify/require | 同上 | 断言（失败即终止） | 与 testify/mock 保持依赖一致性 |
| testify/mock | 同上 | Mock 对象生成 | 丰富的 mock 能力，支持参数匹配、调用次数验证 |
| testing (标准库) | Go 1.24+ | 测试运行器 | 标准库，无需额外依赖 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| gorm.io/driver/sqlite | v1.5.7 (已有) | 测试数据库驱动 | model/taskstore 测试使用真实 SQLite |
| gorm.io/gorm | v1.25.7 (已有) | ORM 测试 | 测试数据库操作 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| testify/mock | go.uber.org/mock (mockgen) | go.uber.org/mock 已在 go.sum 中作为间接依赖，但用户明确选择 testify/mock |
| 真实 SQLite | sqlmock (Docker 容器化) | 用户明确要求真实 SQLite，不污染正式数据 |

**Installation:**
```bash
go get github.com/stretchr/testify@v1.11.1
```

**Version verification:** [VERIFIED: go list -m] testify v1.10.0 已在 go.sum 中，v1.11.1 为最新版本。

## Package Legitimacy Audit

> 本阶段仅安装 1 个新直接依赖（testify），其余均为已有依赖。

| Package | Registry | Age | Downloads | Source Repo | slopcheck | Disposition |
|---------|----------|-----|-----------|-------------|-----------|-------------|
| github.com/stretchr/testify | Go modules | 10+ years | 极高 | github.com/stretchr/testify | [VERIFIED: go modules] | Approved |

**Packages removed due to slopcheck [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

*testify 是 Go 生态中最成熟的测试框架，已存在 10+ 年，被几乎所有 Go 项目使用。*

## Architecture Patterns

### System Architecture Diagram

```text
┌─────────────────────────────────────────────────────────────────┐
│                    测试架构分层                                     │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  handler_test.go ──────┐                                        │
│    ├─ FileHandler 测试  │                                        │
│    ├─ AuthHandler 测试  │                                        │
│    └─ Request 测试      │                                        │
│                         ▼                                        │
│  ┌──────────────────────────────────────┐                       │
│  │         接口层 (新增)                  │                       │
│  │  FileService  AuthService            │                       │
│  │  (定义在 handler 包内)                │                       │
│  └──────┬───────────────┬───────────────┘                       │
│         │               │                                        │
│    ┌────▼────┐    ┌─────▼─────┐                                 │
│    │Mock 实现│    │ 真实实现    │                                  │
│    │(测试用) │    │(生产用)    │                                   │
│    └─────────┘    └───────────┘                                  │
│                                                                 │
│  model_test.go ──────────────┐                                  │
│    ├─ File CRUD 测试         │                                   │
│    ├─ Task CRUD 测试         │                                   │
│    └─ UploadHistory 测试     │                                   │
│                              ▼                                   │
│  ┌──────────────────────────────────────┐                       │
│  │     测试专用 SQLite (t.TempDir)       │                       │
│  │  InitTestDB(t) → 临时 .db 文件       │                       │
│  │  AutoMigrate → 真实表结构             │                       │
│  └──────────────────────────────────────┘                       │
│                                                                 │
│  taskstore_test.go ──────────┐                                  │
│    ├─ BuildIdentitySHA1 测试 │                                   │
│    ├─ ClaimOrCreate 测试     │                                    │
│    ├─ Heartbeat 测试         │                                    │
│    └─ 状态流转测试            │                                   │
│                              ▼                                   │
│  ┌──────────────────────────────────────┐                       │
│  │     共享测试 DB (通过 model.InitTestDB)│                       │
│  └──────────────────────────────────────┘                       │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Recommended Project Structure

```
internal/
├── handler/
│   ├── file.go              # 现有文件操作
│   ├── auth.go              # 现有认证逻辑
│   ├── request.go           # 现有请求上下文
│   ├── service.go           # 新增：接口定义（FileService, AuthService）
│   ├── file_test.go         # 新增：FileHandler 测试
│   ├── auth_test.go         # 新增：AuthHandler 测试
│   ├── request_test.go      # 新增：Request 测试
│   └── testdata/            # 新增：测试数据（可选）
├── model/
│   ├── init.go              # 现有数据库初始化
│   ├── test_helper.go       # 新增：导出的 InitTestDB 函数（供跨包测试使用）
│   ├── test_helper_test.go  # 新增：model 包内部测试辅助
│   ├── file_test.go         # 新增：File 模型测试
│   ├── task_test.go         # 新增：Task 模型测试
│   └── method_test.go       # 新增：通用方法测试
├── taskstore/
│   ├── store.go             # 现有任务管理
│   └── store_test.go        # 新增：taskstore 测试（通过 model.InitTestDB 初始化 DB）
```

### Pattern 1: 接口抽象 + 依赖注入

**What:** 为 handler 包的外部依赖定义接口，通过构造函数注入 mock 实现
**When to use:** handler 包中所有调用外部 SDK（go-bdpan、bdtools）的地方
**Example:**
```go
// Source: 项目内部设计，基于 D-03 决策

// internal/handler/service.go — 接口定义

// FileService 封装文件相关的外部 API 调用
type FileService interface {
    GetFileList(token string, req *bdpan.GetFileListReq) (*bdpan.GetFileListRes, error)
    GetFileByPath(token, path string) (*bdpan.FileInfo, error)
    DeleteFiles(token string, paths ...string) (*bdpan.ManageFileRes, error)
    RenameFiles(token string, managers ...*bdpan.FileManager) (*bdpan.ManageFileRes, error)
    GetDirAllFiles(token, dir string) ([]*bdpan.FileInfo, error)
    BatchGetFileInfos(token string, fsids []uint64) ([]*bdpan.FileInfo, error)
    UploadFile(token, fromPath, toPath string, args ...any) (*bdpan.CreateFileRes, error)
}

// AuthService 封装认证相关的外部 API 调用
type AuthService interface {
    GetUserInfo(token string) (*bdpan.GetUserInfoRes, error)
    GetPanInfo(token string) (*bdpan.GetPanInfoRes, error)
}

// FileHandler 修改为接收接口
type FileHandler struct {
    accessToken string
    limit       int32
    fileSvc     FileService    // 新增：可注入的文件服务
    authSvc     AuthService    // 新增：可注入的认证服务
}

// NewFileHandler 创建 FileHandler，支持依赖注入
func NewFileHandler(token string, fileSvc FileService, authSvc AuthService) *FileHandler {
    return &FileHandler{
        accessToken: token,
        limit:       1000,
        fileSvc:     fileSvc,
        authSvc:     authSvc,
    }
}

// GetFileHandler 保持向后兼容，使用真实实现
func GetFileHandler() *FileHandler {
    if fileHandler == nil {
        fileHandler = NewFileHandler(config.GetAccessToken(), &defaultFileService{}, &defaultAuthService{})
    }
    return fileHandler
}
```

### Pattern 2: 测试专用数据库初始化（导出版本）

**What:** 提供 `InitTestDB(t *testing.T) *gorm.DB` 导出函数，定义在非测试文件中，使用临时 SQLite 文件初始化测试数据库
**When to use:** model 包内部测试和 taskstore 等跨包测试
**Why exported:** taskstore 包的测试需要调用 `model.InitTestDB(t)` 来初始化 model 包的全局 db 变量。如果定义在 `_test.go` 文件中，则只能在 model 包内部使用，无法跨包导入。
**Example:**
```go
// Source: 基于现有 model/init.go 的 InitSqlite 模式

// internal/model/test_helper.go（非 _test.go 文件，可跨包导入）

// InitTestDB 初始化测试专用数据库，使用 t.TempDir() 创建临时文件。
// 该函数是导出的，供 model 包内部测试和 taskstore 等跨包测试使用。
func InitTestDB(t *testing.T) *gorm.DB {
    t.Helper()

    // 重置全局状态
    db = nil
    dbErr = nil
    once1 = sync.Once{}

    dir := t.TempDir()
    dsn := filepath.Join(dir, "test.db") +
        "?_journal_mode=wal&_synchronous=normal&_busy_timeout=5000" +
        "&_foreign_keys=on&mode=rwc&check_same_thread=false"

    var err error
    db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Silent),
    })
    if err != nil {
        t.Fatalf("打开测试数据库失败: %v", err)
    }

    if err := db.AutoMigrate(&UploadHistory{}, &File{}, &Quick{}, &Task{}, &TaskChild{}); err != nil {
        t.Fatalf("测试数据库迁移失败: %v", err)
    }

    t.Cleanup(func() {
        db = nil
        dbErr = nil
        once1 = sync.Once{}
    })

    return db
}
```

### Pattern 3: 表驱动测试模式

**What:** 使用结构体切片定义测试用例，通过 t.Run() 运行独立子测试
**When to use:** 所有多场景测试函数（D-09 要求）
**Example:**
```go
// Source: Go 社区标准实践 + D-09/D-10/D-11/D-12 决策

func TestFormatPath(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {name: "无斜杠后缀", input: "/test/path", expected: "/test/path/"},
        {name: "已有斜杠后缀", input: "/test/path/", expected: "/test/path/"},
        {name: "根路径", input: "/", expected: "/"},
        {name: "空路径", input: "", expected: "/"},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := FormatPath(tt.input)
            require.Equal(t, tt.expected, result)
        })
    }
}

func TestFileHandler_GetFiles(t *testing.T) {
    tests := []struct {
        name        string
        dir         string
        page        int
        mockRes     *bdpan.GetFileListRes
        mockErr     error
        expectedLen int
        expectedErr string
    }{
        {
            name:        "正常获取文件列表",
            dir:         "/test",
            page:        1,
            mockRes:     &bdpan.GetFileListRes{List: []*bdpan.FileInfo{{Path: "/test/file1.txt"}}},
            expectedLen: 1,
        },
        {
            name:        "API 返回错误",
            dir:         "/test",
            page:        1,
            mockErr:     errors.New("网络错误"),
            expectedErr: "网络错误",
        },
        {
            name:        "空目录",
            dir:         "/empty",
            page:        1,
            mockRes:     &bdpan.GetFileListRes{List: []*bdpan.FileInfo{}},
            expectedLen: 0,
        },
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockSvc := new(MockFileService)
            mockSvc.On("GetFileList", mock.Anything, mock.Anything).Return(tt.mockRes, tt.mockErr)

            h := NewFileHandler("test-token", mockSvc, nil)
            files, err := h.GetFiles(tt.dir, tt.page)

            if tt.expectedErr != "" {
                require.Error(t, err)
                require.Contains(t, err.Error(), tt.expectedErr)
            } else {
                require.NoError(t, err)
                require.Len(t, files, tt.expectedLen)
            }
            mockSvc.AssertExpectations(t)
        })
    }
}
```

### Anti-Patterns to Avoid

- **直接测试单例:** 不要直接调用 `GetFileHandler()` 测试，应使用 `NewFileHandler()` 注入 mock
- **测试间依赖:** 每个测试必须独立，使用 `t.Cleanup()` 清理状态
- **mock 过度:** 只 mock 网络层（D-04），文件系统用 `t.TempDir()`，数据库用真实 SQLite
- **忽略错误链:** 测试 `fmt.Errorf("...: %w", err)` 时，使用 `require.ErrorIs()` 验证错误链

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Mock 对象生成 | 手写 mock 结构体 | testify/mock | 自动生成 mock，支持参数匹配、调用次数验证 |
| 断言库 | if + t.Errorf | testify/require | 更丰富的断言（Equal、Contains、ErrorIs、Len 等） |
| 测试数据库 | 内存数据库模拟 | 真实 SQLite + t.TempDir() | 用户明确要求（D-02），更接近生产环境 |
| 临时目录管理 | os.MkdirAll + os.RemoveAll | t.TempDir() | 自动清理，测试隔离 |

**Key insight:** handler 包的核心难点在于外部 SDK 调用（bdpan.*、bdtools.*）散落在各方法中。通过接口抽象将这些调用收敛到 FileService/AuthService 接口，可以在测试时注入 mock 实现，而不需要修改业务逻辑代码。

## Common Pitfalls

### Pitfall 1: 全局单例状态泄漏

**What goes wrong:** 测试间共享 `fileHandler`、`authHandler`、`db` 等全局变量，导致测试结果依赖执行顺序
**Why it happens:** Go 测试默认并行执行，全局变量未重置
**How to avoid:**
```go
// 每个测试前重置单例
func resetHandlerState() {
    fileHandler = nil
    authHandler = nil
}

// 使用 t.Cleanup 自动清理
func TestSomething(t *testing.T) {
    resetHandlerState()
    t.Cleanup(resetHandlerState)
    // ...
}
```
**Warning signs:** 测试单独通过但一起运行时失败

### Pitfall 2: SQLite 并发锁冲突

**What goes wrong:** 多个测试同时写入 SQLite，出现 "database is locked" 错误
**Why it happens:** SQLite WAL 模式下仍然限制并发写入
**How to avoid:**
- 每个测试使用独立的 `t.TempDir()` 数据库文件（推荐）
- 或者使用 `t.Parallel()` 时确保每个测试有独立 DB
- 设置 `busy_timeout=5000` 给足等待时间
**Warning signs:** 测试间歇性失败，错误信息包含 "database is locked"

### Pitfall 3: handler 包 mock 范围不足

**What goes wrong:** 只 mock 了直接依赖，忽略了间接依赖（如 `bdtools.GetFileByPath` 内部又调用 `bdpan.GetFileList`）
**Why it happens:** handler 的 `GetFileByPath` 调用 `bdtools.GetFileByPath`，而 bdtools 内部调用 bdpan SDK
**How to avoid:**
- 接口定义在 handler 层，mock 整个 bdtools/bdpan 调用链
- `FileService.GetFileByPath` 接口方法替代直接调用 `bdtools.GetFileByPath`
**Warning signs:** mock 设置了但从未被调用（mock.AssertExpectations 失败）

### Pitfall 4: output 函数干扰测试输出

**What goes wrong:** handler 方法调用 `output.Infof`、`output.Successf` 等函数，测试时产生大量终端输出
**Why it happens:** output 包直接写入 os.Stdout
**How to avoid:**
- 测试时调用 `output.SetInteractiveMode(true)` 禁用终端输出
- 或者在测试 setup 中设置，teardown 中恢复
**Warning signs:** 测试输出混杂大量业务日志

### Pitfall 5: config 包初始化依赖

**What goes wrong:** handler 测试需要 config 包已初始化，但测试中未正确初始化 config
**Why it happens:** `GetFileHandler()` 内部调用 `config.GetAccessToken()`，需要 config 已初始化
**How to avoid:**
- 使用 `NewFileHandler()` 构造函数注入 token，绕过 config 依赖
- 或者在测试 setup 中调用 `config.Init("")` 初始化默认配置
**Warning signs:** panic: "config not found" 或类似错误

## Code Examples

Verified patterns from official sources:

### testify/mock 基本用法
```go
// Source: https://pkg.go.dev/github.com/stretchr/testify/mock

// 定义 mock
type MockFileService struct {
    mock.Mock
}

func (m *MockFileService) GetFileByPath(token, path string) (*bdpan.FileInfo, error) {
    args := m.Called(token, path)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*bdpan.FileInfo), args.Error(1)
}

// 使用 mock
func TestSomething(t *testing.T) {
    m := new(MockFileService)
    m.On("GetFileByPath", "token", "/test").Return(&bdpan.FileInfo{Path: "/test"}, nil)

    result, err := m.GetFileByPath("token", "/test")
    require.NoError(t, err)
    require.Equal(t, "/test", result.Path)

    m.AssertExpectations(t)
}
```

### testify/require 断言模式
```go
// Source: https://pkg.go.dev/github.com/stretchr/testify/require

require.Equal(t, expected, actual)           // 值相等
require.NoError(t, err)                       // 无错误
require.Error(t, err)                         // 有错误
require.ErrorIs(t, err, target)               // 错误链匹配
require.ErrorContains(t, err, "substring")    // 错误包含子串
require.Len(t, slice, 3)                      // 切片长度
require.Nil(t, ptr)                           // nil 指针
require.True(t, condition)                    // 条件为真
```

### 测试数据库初始化（导出版本，供跨包使用）
```go
// Source: 基于现有 model/init.go 的 InitSqlite 模式

// internal/model/test_helper.go（非 _test.go 文件，可跨包导入）
package model

import (
    "path/filepath"
    "sync"
    "testing"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

// InitTestDB 初始化测试专用数据库，使用 t.TempDir() 创建临时文件。
// 该函数是导出的，供 model 包内部测试和 taskstore 等跨包测试使用。
func InitTestDB(t *testing.T) *gorm.DB {
    t.Helper()

    // 重置全局状态
    db = nil
    dbErr = nil
    once1 = sync.Once{}

    dir := t.TempDir()
    dsn := filepath.Join(dir, "test.db") +
        "?_journal_mode=wal&_synchronous=normal&_busy_timeout=5000" +
        "&_foreign_keys=on&mode=rwc&check_same_thread=false"

    var err error
    db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Silent),
    })
    if err != nil {
        t.Fatalf("打开测试数据库失败: %v", err)
    }

    if err := db.AutoMigrate(&UploadHistory{}, &File{}, &Quick{}, &Task{}, &TaskChild{}); err != nil {
        t.Fatalf("测试数据库迁移失败: %v", err)
    }

    t.Cleanup(func() {
        db = nil
        dbErr = nil
        once1 = sync.Once{}
    })

    return db
}
```

### handler 测试辅助函数
```go
// internal/handler/test_helper_test.go
package handler

import (
    "testing"

    "github.com/wxnacy/bdpan-cli/internal/output"
)

func resetHandlerState() {
    fileHandler = nil
    authHandler = nil
}

func setupTest(t *testing.T) {
    t.Helper()
    resetHandlerState()
    output.SetInteractiveMode(true) // 禁用终端输出
    t.Cleanup(func() {
        resetHandlerState()
        output.SetInteractiveMode(false)
    })
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| 标准库 t.Fatalf 断言 | testify/require 断言 | Phase 3 引入 | 更丰富的断言，更清晰的错误信息 |
| 无 mock 框架 | testify/mock | Phase 3 引入 | 可以 mock 外部依赖，测试 handler 层 |
| 无 CI 测试 | GitHub Actions test.yml | Phase 3 引入 | 自动运行测试，防止回归 |

**Deprecated/outdated:**
- 标准库 `t.Fatalf` + `if` 断言模式：被 testify/require 替代，但现有 config_test.go 保持不变（Phase 4 统一更新）

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | testify v1.11.1 兼容 Go 1.24+ | Standard Stack | 低风险，testify 一直保持向后兼容 |
| A2 | handler 包的 bdpan SDK 调用可以通过接口抽象 | Architecture Patterns | 中风险，如果 bdpan SDK 的函数签名变化需要调整接口 |
| A3 | model 包的全局 db 变量可以在测试中替换 | Common Pitfalls | 低风险，基于源码分析确认 db 是包级变量 |

## Open Questions (RESOLVED)

1. **handler 包接口粒度** (RESOLVED)
   - What we know: handler 直接调用 bdpan.GetFileList、bdtools.GetFileByPath、bdpan.DeleteFiles 等函数
   - What's unclear: 接口应该多细？每个 SDK 函数一个接口方法，还是按功能分组？
   - Decision: 按功能分组为 FileService 和 AuthService 两个接口，覆盖 handler 包所有外部调用
   - Rationale: 接口过多增加维护成本，两个接口按职责划分（文件操作 vs 认证），符合单一职责原则

2. **model 包测试范围** (RESOLVED)
   - What we know: model 包有 File、Task、UploadHistory、Quick、User、Pan 等模型
   - What's unclear: User 和 Pan 模型依赖 bdpan SDK 的 GetUserInfoRes/GetPanInfoRes，是否需要测试？
   - Decision: 优先测试 File、Task、UploadHistory（有完整 CRUD），User/Pan 仅测试构造函数
   - Rationale: User/Pan 模型主要是数据容器，构造函数验证即可；File/Task/UploadHistory 有复杂查询逻辑需要覆盖

3. **taskstore 包 isAlive 函数** (RESOLVED)
   - What we know: isAlive 使用 syscall.Kill 检测进程存活
   - What's unclear: 测试环境中如何模拟进程不存在的情况？
   - Decision: 测试 isAlive 时使用当前进程 PID（一定存活）和一个不存在的 PID（如 99999），同时测试心跳时间在 15 秒内/外的场景
   - Rationale: syscall.Kill(pid, 0) 对不存在的 PID 返回 ESRCH，对当前进程返回 nil，这是可预测的行为

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | 所有测试 | ✓ | 1.25.4 | — |
| CGO (go-sqlite3) | model/taskstore 测试 | ✓ | CGO_ENABLED=1 | — |
| testify | 断言 + mock | ✓ (go.sum) | v1.10.0 | 需 go get 提升为直接依赖 |
| gorm + sqlite | 数据库测试 | ✓ | gorm v1.25.7, sqlite v1.5.7 | — |
| GitHub Actions | CI 配置 | ✓ | — | — |

**Missing dependencies with no fallback:** none

**Missing dependencies with fallback:** none — 所有依赖均已可用

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go 标准库 testing + testify v1.10.0 |
| Config file | none — Go 原生测试，无需配置文件 |
| Quick run command | `go test ./internal/handler/... ./internal/model/... ./internal/taskstore/... -v -count=1` |
| Full suite command | `go test ./... -v -count=1 -cover` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| TEST-01 | handler 包单元测试 | unit | `go test ./internal/handler/... -v -cover` | ❌ Wave 0 |
| TEST-02 | taskstore 包单元测试 | unit | `go test ./internal/taskstore/... -v -cover` | ❌ Wave 0 |
| TEST-03 | model 包单元测试 | unit | `go test ./internal/model/... -v -cover` | ❌ Wave 0 |
| TEST-04 | 表驱动测试模式 | unit | 同上（表驱动是代码模式，不是独立功能） | ❌ Wave 0 |
| TEST-05 | CI 自动测试 | ci | `act -j test` 或推送触发 GitHub Actions | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/handler/... -v -count=1`（或对应包）
- **Per wave merge:** `go test ./... -v -count=1 -cover`
- **Phase gate:** Full suite green + handler 覆盖率 > 70% before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `go get github.com/stretchr/testify@v1.11.1` — 安装 testify 作为直接依赖
- [ ] `internal/model/test_helper.go` — 导出的 InitTestDB 测试数据库初始化函数
- [ ] `internal/handler/service.go` — FileService/AuthService 接口定义
- [ ] `internal/handler/test_helper_test.go` — handler 测试辅助函数（重置单例、禁用输出）
- [ ] `.github/workflows/test.yml` — CI 测试工作流配置

## Sources

### Primary (HIGH confidence)
- [VERIFIED: go list -m] github.com/stretchr/testify v1.10.0 已在 go.sum 中
- [VERIFIED: go list -m] gorm.io/driver/sqlite v1.5.7 已在 go.mod 中
- [VERIFIED: go list -m] gorm.io/gorm v1.25.7 已在 go.mod 中
- [VERIFIED: go env] CGO_ENABLED=1，支持 go-sqlite3
- [VERIFIED: 源码分析] internal/model/init.go — 数据库初始化模式
- [VERIFIED: 源码分析] internal/handler/file.go — FileHandler 结构和依赖
- [VERIFIED: 源码分析] internal/handler/auth.go — AuthHandler 结构和依赖
- [VERIFIED: 源码分析] internal/taskstore/store.go — taskstore 函数和依赖

### Secondary (MEDIUM confidence)
- [CITED: pkg.go.dev/github.com/stretchr/testify] testify/mock 和 testify/require API
- [CITED: .github/workflows/release.yml] GitHub Actions 配置模式参考

### Tertiary (LOW confidence)
- [ASSUMED] handler 包接口粒度设计（FileService/AuthService 分组）— 基于源码分析推断，未与用户确认

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — testify 已在 go.sum 中，版本已验证
- Architecture: HIGH — 基于源码分析，接口抽象方案成熟
- Pitfalls: HIGH — 基于 Go 测试最佳实践和项目代码分析

**Research date:** 2026-06-07
**Valid until:** 2026-07-07 (30 天，Go 生态稳定)

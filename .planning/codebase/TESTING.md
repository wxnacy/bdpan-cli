# 测试规范

**分析日期：** 2026-06-06

## 测试框架

**测试工具：**
- Go 标准库 `testing` 包
- 无第三方测试框架依赖

**测试运行：**
```bash
# 运行所有测试
go test ./...

# 运行特定包测试
go test ./internal/config/...
go test ./internal/qrcode/...

# 运行特定测试
go test -run TestInit_DefaultLoads ./internal/config/

# 详细输出
go test -v ./...

# 覆盖率报告
go test -cover ./...
```

## 测试文件组织

**文件命名：**
- 测试文件与被测文件同包
- 使用 `_test.go` 后缀
- 示例：`config.go` → `config_test.go`、`qrcode.go` → `qrcode_test.go`

**当前测试文件：**
- `internal/config/config_test.go` - 配置初始化测试
- `internal/qrcode/qrcode_test.go` - 二维码渲染测试

**目录结构：**
```
internal/
├── config/
│   ├── config.go
│   └── config_test.go
├── qrcode/
│   ├── qrcode.go
│   └── qrcode_test.go
└── ...
```

## 测试结构

**测试函数命名：**
- 使用 `Test` 前缀 + 被测函数名 + 场景描述
- 使用驼峰命名法
- 示例：`TestInit_DefaultLoads`、`TestInit_MergeFileOverrides`

**测试组织模式：**
```go
func TestInit_DefaultLoads(t *testing.T) {
    // 1. 准备（Arrange）
    resetConfigState()

    // 2. 执行（Act）
    if err := Init(""); err != nil {
        t.Fatalf("Init returned error: %v", err)
    }

    // 3. 断言（Assert）
    cfg := Get()
    if cfg == nil {
        t.Fatalf("config is nil after Init")
    }
    if cfg.DataDir == "" {
        t.Fatalf("expected DataDir to be set, got empty")
    }
}
```

**测试辅助函数：**
- 定义包级辅助函数
- 示例：
  ```go
  // resetConfigState 重置包状态，用于测试隔离
  func resetConfigState() {
      config = nil
      initOnce = sync.Once{}
  }
  ```

## 测试模式

**表驱动测试：**
- 当前项目未使用表驱动测试
- 建议在需要测试多场景时采用：
  ```go
  tests := []struct {
      name     string
      input    string
      expected string
  }{
      {"empty path", "", ""},
      {"root path", "/", "/"},
      {"nested path", "/dir/file", "/dir/file"},
  }
  for _, tt := range tests {
      t.Run(tt.name, func(t *testing.T) {
          result := FormatPath(tt.input)
          if result != tt.expected {
              t.Errorf("FormatPath(%q) = %q, want %q", tt.input, result, tt.expected)
          }
      })
  }
  ```

**临时目录测试：**
- 使用 `t.TempDir()` 创建临时目录
- 示例：
  ```go
  func TestInit_MergeFileOverrides(t *testing.T) {
      resetConfigState()
      dir := t.TempDir()
      yaml := "data_dir: \"~/.bdtestdir\"\n"
      p := filepath.Join(dir, "conf.yaml")
      if err := os.WriteFile(p, []byte(yaml), 0o644); err != nil {
          t.Fatalf("write file: %v", err)
      }
      // 测试逻辑...
  }
  ```

**错误测试：**
- 验证错误情况：
  ```go
  func TestInit_NonYAMLErr(t *testing.T) {
      resetConfigState()
      dir := t.TempDir()
      bad := filepath.Join(dir, "bad.txt")
      os.WriteFile(bad, []byte("not yaml"), 0o644)
      if err := Init(bad); err == nil {
          t.Fatalf("expected error for non-yaml file, got nil")
      }
  }
  ```

**幂等性测试：**
- 验证操作只执行一次：
  ```go
  func TestInit_OnlyOnce(t *testing.T) {
      resetConfigState()
      dir := t.TempDir()
      p1 := filepath.Join(dir, "a.yaml")
      p2 := filepath.Join(dir, "b.yaml")
      os.WriteFile(p1, []byte("data_dir: \"~/.onlyonce-a\"\n"), 0o644)
      os.WriteFile(p2, []byte("data_dir: \"~/.onlyonce-b\"\n"), 0o644)

      if err := Init(p1); err != nil {
          t.Fatalf("Init p1 error: %v", err)
      }
      first := Get().DataDir

      if err := Init(p2); err != nil {
          t.Fatalf("Init p2 error: %v", err)
      }
      second := Get().DataDir

      if first != second {
          t.Fatalf("expected Init to run once; got different DataDir: %s vs %s", first, second)
      }
  }
  ```

## 测试覆盖

**当前覆盖情况：**
- `internal/config` - 有测试（配置初始化、合并、幂等性）
- `internal/qrcode` - 有测试（ANSI 渲染、缩放计算）
- 其他包 - 无测试

**测试缺口：**
- `cmd/` - 命令层无测试
- `internal/handler` - 业务逻辑无测试
- `internal/downloader` - 下载器无测试
- `internal/model` - 数据模型无测试
- `internal/terminal` - 终端 UI 无测试

## 测试最佳实践

**测试隔离：**
- 每个测试重置共享状态
- 使用 `t.TempDir()` 管理临时文件
- 避免测试间依赖

**断言模式：**
- 使用 `t.Fatalf()` 处理致命错误
- 使用 `t.Errorf()` 报告非致命错误
- 提供清晰的错误信息：
  ```go
  if cfg.DataDir == "" {
      t.Fatalf("expected DataDir to be set, got empty")
  }
  ```

**测试数据：**
- 使用 `t.TempDir()` 创建临时目录
- 使用 `os.WriteFile()` 创建测试文件
- 避免硬编码路径

## 集成测试

**当前状态：**
- 无集成测试框架
- 无 CI/CD 测试配置

**建议：**
- 添加 `TestMain` 进行全局设置
- 使用构建标签分离集成测试：
  ```go
  //go:build integration
  func TestIntegration_Download(t *testing.T) {
      // 需要真实 API 调用的测试
  }
  ```

## 性能测试

**当前状态：**
- 无性能测试

**建议：**
- 添加基准测试：
  ```go
  func BenchmarkGetFileByPath(b *testing.B) {
      for i := 0; i < b.N; i++ {
          GetFileByPath("/test/path")
      }
  }
  ```

## Mock 和 Stub

**当前状态：**
- 无 Mock 框架
- 直接调用真实实现

**建议：**
- 使用接口抽象外部依赖
- 使用 `testify/mock` 或自定义 Mock：
  ```go
  type FileService interface {
      GetFileByPath(path string) (*FileInfo, error)
  }

  type MockFileService struct {
      mock.Mock
  }

  func (m *MockFileService) GetFileByPath(path string) (*FileInfo, error) {
      args := m.Called(path)
      return args.Get(0).(*FileInfo), args.Error(1)
  }
  ```

## 测试工具

**当前使用：**
- `go test` - 标准测试工具
- `t.TempDir()` - 临时目录管理
- `os.WriteFile()` - 测试文件创建

**建议添加：**
- `testify` - 更丰富的断言
- `go-mock` - Mock 框架
- `go-cmp` - 深度比较

## CI/CD 集成

**当前状态：**
- 无 CI/CD 测试配置
- 仅有 `release.yml` 用于发布

**建议：**
- 添加 GitHub Actions 测试工作流：
  ```yaml
  name: Test
  on: [push, pull_request]
  jobs:
    test:
      runs-on: ubuntu-latest
      steps:
        - uses: actions/checkout@v3
        - uses: actions/setup-go@v4
          with:
            go-version: '1.24'
        - run: go test ./...
  ```

---

*测试分析：2026-06-06*

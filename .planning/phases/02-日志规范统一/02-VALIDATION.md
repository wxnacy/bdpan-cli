# Phase 2: 日志规范统一 - Validation Strategy

**Phase:** 02-日志规范统一
**Requirements:** LOG-01, LOG-02, LOG-03
**Created:** 2026-06-07

## Validation Overview

Phase 2 的核心变更涉及日志基础设施改造和代码替换。验证策略分为三个层次：编译验证、单元测试、集成验证。

## Requirement Validation Map

### LOG-01: 建立日志分层规范（用户输出/调试日志/错误日志）

| Validation | Method | Command | Expected Result | Plan |
|------------|--------|---------|-----------------|------|
| logger 包四级函数存在 | grep | `grep -c "func Debugf\|func Infof\|func Warnf\|func Errorf" internal/logger/logger.go` | 4 | 02-01 |
| output 包四级函数存在 | grep | `grep -c "func Infof\|func Successf\|func Errorf\|func Warnf" internal/output/output.go` | 4 | 02-01 |
| logger 不依赖 go-bdpan | grep | `grep -c "go-bdpan" internal/logger/logger.go internal/logger/init.go` | 0 | 02-01 |
| TerminalFormatter 存在 | grep | `grep -c "TerminalFormatter" internal/logger/formatter.go` | >= 1 | 02-01 |
| FileFormatter 存在（per D-12） | grep | `grep -c "FileFormatter" internal/logger/formatter.go` | >= 1 | 02-01 |
| FileFormatter 输出 caller 信息 | grep | `grep -c "HasCaller\|Caller.File\|Caller.Line" internal/logger/formatter.go` | >= 1 | 02-01 |
| 双 logrus 实例 | grep | `grep -c "terminalLogger\|fileLogger" internal/logger/init.go` | >= 2 | 02-01 |
| output 包单元测试通过 | test | `go test ./internal/output/... -v -count=1` | PASS | 02-01 |
| logger 包编译通过 | build | `go build ./internal/logger/...` | 0 errors | 02-01 |

### LOG-02: 统一使用 logger 包替代 fmt.Printf 输出调试信息

| Validation | Method | Command | Expected Result | Plan |
|------------|--------|---------|-----------------|------|
| handler/ 无残留 fmt.Printf | grep | `grep -rn "fmt\.Print" internal/handler/ --include="*.go" \| grep -v _test.go \| grep -v "//"` | empty | 02-03 |
| handler/ 无残留 logger.Printf | grep | `grep -rn "logger\.Printf" internal/handler/ --include="*.go" \| grep -v _test.go \| grep -v "//"` | empty | 02-03 |
| cmd/ 无残留 logger.Printf | grep | `grep -rn "logger\.Printf" cmd/ --include="*.go" \| grep -v _test.go \| grep -v "//"` | empty | 02-02 |
| terminal/ 无残留 logger.Infof | grep | `grep -rn "logger\.Infof" internal/terminal/ --include="*.go" \| grep -v _test.go \| grep -v "//"` | empty | 02-03 |
| handler/ 使用 output 包 | grep | `grep -c "output\.\(Infof\|Successf\|Errorf\|Warnf\)" internal/handler/file.go` | >= 10 | 02-03 |
| cmd/ 使用 output 包 | grep | `grep -c "output\.\(Infof\|Successf\|Errorf\|Warnf\)" cmd/root.go` | >= 1 | 02-02 |
| handler/ 编译通过 | build | `go build ./internal/handler/...` | 0 errors | 02-03 |
| cmd/ 编译通过 | build | `go build ./cmd/...` | 0 errors | 02-02 |
| terminal/ 编译通过 | build | `go build ./internal/terminal/...` | 0 errors | 02-03 |

### LOG-03: 确保 --verbose 参数正确控制日志级别

| Validation | Method | Command | Expected Result | Plan |
|------------|--------|---------|-----------------|------|
| root.go 有 SetLogLevel 调用 | grep | `grep -c "logger\.SetLogLevel" cmd/root.go` | >= 1 | 02-02 |
| root.go 有 bdpan.SetLogLevel 调用 | grep | `grep -c "bdpan\.SetLogLevel" cmd/root.go` | >= 1 | 02-02 |
| SetFileOnly 函数存在 | grep | `grep -c "func SetFileOnly" internal/logger/init.go` | 1 | 02-01 |
| 交互式模式调用 SetFileOnly | grep | `grep -c "logger\.SetFileOnly\|SetFileOnly()" cmd/root.go` | >= 1 | 02-02 |

## Acceptance Criteria Validation

### Plan 02-01: logger/output 基础设施

**编译验证:**
```bash
cd /Users/wxnacy/Projects/bdpan-cli
go build ./internal/logger/...
go build ./internal/output/...
```

**单元测试:**
```bash
go test ./internal/output/... -v -count=1
```

**格式验证（per D-12, D-13）:**
```bash
# TerminalFormatter 存在
grep "TerminalFormatter" internal/logger/formatter.go

# FileFormatter 存在（per D-12，包含 caller 信息）
grep "FileFormatter" internal/logger/formatter.go
grep "HasCaller\|Caller.File\|Caller.Line" internal/logger/formatter.go

# 双实例架构
grep "terminalLogger" internal/logger/init.go
grep "fileLogger" internal/logger/init.go
grep "SetReportCaller" internal/logger/init.go
```

**日志轮转验证（per D-15）:**
```bash
grep "WithRotationCount(7)" internal/logger/init.go
```

### Plan 02-02: cmd 层适配

**编译验证:**
```bash
go build ./cmd/...
```

**替换验证:**
```bash
# cmd/ 中无残留 logger.Printf
grep -rn "logger\.Printf" cmd/ --include="*.go" | grep -v _test.go | grep -v "// "

# cmd/ 中使用 output 包
grep -rn "output\.\(Infof\|Successf\|Errorf\|Warnf\)" cmd/ --include="*.go"

# --verbose 处理
grep "logger\.SetLogLevel" cmd/root.go
grep "bdpan\.SetLogLevel" cmd/root.go
```

### Plan 02-03: handler/terminal 层适配

**编译验证:**
```bash
go build ./internal/handler/...
go build ./internal/terminal/...
```

**替换验证:**
```bash
# handler/ 无残留 fmt.Printf（排除注释和测试）
grep -rn "fmt\.Print" internal/handler/ --include="*.go" | grep -v _test.go | grep -v "// "

# handler/ 无残留 logger.Printf
grep -rn "logger\.Printf" internal/handler/ --include="*.go" | grep -v _test.go | grep -v "// "

# terminal/ 无残留 logger.Infof（全部降级为 Debugf）
grep -rn "logger\.Infof" internal/terminal/ --include="*.go" | grep -v _test.go | grep -v "// "

# terminal/ 使用 Debugf
grep -rn "logger\.Debugf" internal/terminal/ --include="*.go" | head -5
```

## End-to-End Validation

**全项目编译:**
```bash
go build ./...
```

**全项目测试:**
```bash
go test ./... -count=1
```

**grep 综合验证:**
```bash
# 整个项目中无残留 logger.Printf（排除测试和注释）
grep -rn "logger\.Printf" internal/ cmd/ --include="*.go" | grep -v _test.go | grep -v "// "

# handler/ 中无残留 fmt.Printf
grep -rn "fmt\.Print" internal/handler/ --include="*.go" | grep -v _test.go | grep -v "// "
```

## Risk Areas

| Risk | Mitigation | Validation |
|------|-----------|------------|
| 双 logger 实例导致日志重复 | terminalLogger 写 stdout，fileLogger 写文件，互不干扰 | 单元测试验证输出目标 |
| FileFormatter caller 信息为空 | SetReportCaller(true) 必须在 fileLogger 上启用 | 单元测试验证格式包含 file.go:line |
| logger.Printf 替换遗漏 | grep 全面扫描 | 编译 + grep 验证 |
| output 包交互式模式竞态条件 | 使用 sync.RWMutex 保护 interactiveMode | 单元测试并发场景 |

## Sign-off Checklist

- [ ] `go build ./...` 编译通过
- [ ] `go test ./... -count=1` 测试通过
- [ ] logger 包不依赖 go-bdpan
- [ ] formatter.go 包含 TerminalFormatter 和 FileFormatter
- [ ] FileFormatter 输出包含 caller 信息（file.go:line）
- [ ] handler/ 中无残留 fmt.Printf 和 logger.Printf
- [ ] cmd/ 中无残留 logger.Printf
- [ ] terminal/ 中无残留 logger.Infof
- [ ] --verbose 参数正确控制日志级别
- [ ] SetFileOnly 函数存在且被调用

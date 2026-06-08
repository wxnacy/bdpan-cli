---
status: complete
phase: 02-日志规范统一
source: [02-01-SUMMARY.md, 02-02-SUMMARY.md, 02-03-SUMMARY.md]
started: 2026-06-07T12:15:00Z
updated: 2026-06-07T23:10:00Z
---

## Current Test
<!-- OVERWRITE each test - shows where we are -->

number: 5
name: 错误信息格式
expected: |
  触发一个错误场景（如访问不存在的路径），确认错误信息格式为 `✗ Error: 用户友好信息`，并提示查看日志
awaiting: testing complete

## Tests

### 1. output 包符号前缀
expected: 运行 `bdpan list` 命令，观察输出是否使用符号前缀（✓ 表示成功、✗ 表示错误、⚠ 表示警告）
result: issue
reported: "没有前缀符号"
severity: major

### 2. --verbose 参数控制
expected: 运行 `bdpan --verbose list` 命令，观察是否显示 Debug 级别日志（如函数入口、参数值等调试信息）
result: pass

### 3. 日志文件格式
expected: 检查 `~/.local/share/bdpan/logs/` 目录下的日志文件，确认格式为 `YYYY-MM-DD HH:MM:SS [LEVEL] file.go:line 消息`（包含调用位置）
result: pass

### 4. 交互式模式日志隔离
expected: 运行 `bdpan` 进入交互式模式，确认终端不显示 Debug 级别日志，日志只输出到文件
result: pass
note: 已修复多个问题：添加 SetInteractiveMode 调用、配置 SDK logger 写入同一文件、恢复用户操作日志为 INFO 级别、修复 caller 信息显示实际文件和行号

### 5. 错误信息格式
expected: 触发一个错误场景（如访问不存在的路径），确认错误信息格式为 `✗ Error: 用户友好信息`，并提示查看日志
result: pass

## Summary

total: 5
passed: 4
issues: 1
pending: 0
skipped: 0

## Gaps

- truth: "bdpan list 命令输出使用符号前缀（✓/✗/⚠）"
  status: failed
  reason: "User reported: 没有前缀符号"
  severity: major
  test: 1
  artifacts: []
  missing: []
  note: "设计如此 - list 命令显示表格数据，不使用符号前缀。符号前缀用于操作状态消息（Successf/Errorf/Warnf）"

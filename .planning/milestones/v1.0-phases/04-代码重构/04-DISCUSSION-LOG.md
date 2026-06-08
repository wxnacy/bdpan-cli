# Phase 4: 代码重构 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-08
**Phase:** 4-代码重构
**Areas discussed:** file.go 拆分策略, bdpan.go 拆分策略, config 初始化统一方案, 拆分顺序与依赖处理, io/ioutil 替换策略, 接口抽象扩展, Import 管理与循环依赖

---

## file.go 拆分策略

### Q1: 拆分方式

| Option | Description | Selected |
|--------|-------------|----------|
| 按操作类型拆分 | handler.go(~50行) + download.go(~500行) + upload.go(~200行) + manage.go(~200行) | ✓ |
| 按功能域拆分 | file_transfer.go(~700行) + file_ops.go(~250行) + file_query.go(~200行) | |

**User's choice:** 按操作类型拆分（推荐）
**Notes:** 用户选择了按操作类型拆分，下载/上传/管理操作分离更清晰

### Q2: download.go 是否进一步拆分

| Option | Description | Selected |
|--------|-------------|----------|
| 保持单一 download.go | ~500行在阈值边界内 | ✓ |
| 按下载类型再拆 | download_cmd.go + download_dir.go + download_file.go | |

**User's choice:** 保持单一 download.go
**Notes:** 500行在阈值边界，不值得进一步拆分

### Q3: FileHandler 结构体定义位置

| Option | Description | Selected |
|--------|-------------|----------|
| handler.go 放结构体+单例 | FileHandler 定义、GetFileHandler()、NewFileHandler() | ✓ |
| 保留 file.go 作为入口 | FileHandler 定义留在 file.go | |

**User's choice:** handler.go 放结构体+单例（推荐）

### Q4: 工具函数位置

| Option | Description | Selected |
|--------|-------------|----------|
| 放 handler.go 底部 | FormatPath() 和 PrintFileInfo() 放在 handler.go | ✓ |
| 移到独立工具包 | 移到 pkg/bdtools/ 或 internal/utils/ | |

**User's choice:** 放 handler.go 底部
**Notes:** 这两个函数不依赖外部包，放在 handler.go 底部即可

---

## bdpan.go 拆分策略

### Q1: 拆分方式

| Option | Description | Selected |
|--------|-------------|----------|
| 按 Elm 架构拆分 | model.go(~310行) + update.go(~440行) + view.go(~320行) + bdpan.go(~500行) | ✓ |
| 按功能模块拆分 | filelist.go(~500行) + navigation.go(~400行) + task.go(~400行) + ui.go(~300行) | |

**User's choice:** 按 Elm 架构拆分（推荐）
**Notes:** Bubble Tea 天然遵循 Elm 架构，拆分与架构对齐

### Q2: bdpan.go 剩余部分是否进一步拆分

| Option | Description | Selected |
|--------|-------------|----------|
| 保持单一 bdpan.go | 任务管理+消息发送+状态工具全部保留 | ✓ |
| 进一步拆分 | task_model.go + message.go + bdpan.go | |

**User's choice:** 保持单一 bdpan.go
**Notes:** ~500行在阈值边界，最小化拆分

### Q3: 任务管理方法位置

| Option | Description | Selected |
|--------|-------------|----------|
| 合并到现有 task.go | AddTask/DoneTask 等移入 task.go（119→320行） | ✓ |
| 新建 task_manager.go | task.go 保留类型定义，新增 task_manager.go | |

**User's choice:** 合并到现有 task.go（推荐）

### Q4: Send*/Is* 方法处理

| Option | Description | Selected |
|--------|-------------|----------|
| 最小化拆分 | Send* 和 Is*/Has*/Can* 留在 bdpan.go | ✓ |
| 激进拆分 | Send* 移到独立 message.go | |

**User's choice:** 最小化拆分（推荐）

---

## config 初始化统一方案

### Q1: 如何处理重叠函数

| Option | Description | Selected |
|--------|-------------|----------|
| 删除死代码，保留单一 Init | 删除 InitConfig/InitConfigByCode/ReInitConfig/FormatConfig | ✓ |
| 保留 Init + ReInit，删除其他 | 保留 ReInitConfig 改为调用 Init | |

**User's choice:** 删除死代码，保留单一 Init（推荐）
**Notes:** InitConfig、InitConfigByCode、ReInitConfig 都没有外部调用者

### Q2: 测试同步更新

| Option | Description | Selected |
|--------|-------------|----------|
| 同步更新测试 | 删除死代码后检查并更新 config_test.go | ✓ |
| 后续处理 | 先删除，测试更新放后续 plan | |

**User's choice:** 同步更新测试（推荐）

### Q3: 是否扩大范围清理

| Option | Description | Selected |
|--------|-------------|----------|
| 严格按 REF-03 范围 | 不清理 auth.go 注释代码和 go.mod | ✓ |
| 扩大范围清理注释代码 | 顺便清理 auth.go 中注释掉的 ReInitConfig | |

**User's choice:** 严格按 REF-03 范围（推荐）

---

## 拆分顺序与依赖处理

### Q1: 执行顺序

| Option | Description | Selected |
|--------|-------------|----------|
| file.go → bdpan.go → config | 先拆有测试保护的 handler | ✓ |
| config → file.go → bdpan.go | 先做最简单的 config | |
| bdpan.go → file.go → config | 先处理最大的文件 | |

**User's choice:** file.go → bdpan.go → config（推荐）

### Q2: 测试迁移

| Option | Description | Selected |
|--------|-------------|----------|
| 确保现有测试通过 | 拆分后运行 go test，不新增测试 | ✓ |
| 拆分时补充测试 | 拆分后为每个新文件补充测试 | |

**User's choice:** 确保现有测试通过（推荐）

### Q3: 函数可见性

| Option | Description | Selected |
|--------|-------------|----------|
| 不改变可见性 | 只移动代码位置，保持对外 API 不变 | ✓ |
| 顺便调整可见性 | 将 FormatPath/PrintFileInfo 改为私有 | |

**User's choice:** 不改变可见性（推荐）

### Q4: Plan 拆分

| Option | Description | Selected |
|--------|-------------|----------|
| 每个需求独立 plan | REF-01/02/03/04 各一个 plan | ✓ |
| 单一 plan | 所有重构放在一个 plan | |

**User's choice:** 每个需求独立 plan（推荐）

---

## io/ioutil 替换策略

### Q1: 替换方式

| Option | Description | Selected |
|--------|-------------|----------|
| 直接替换为 os.ReadFile | 只有 fileContent.go:44 一处 | ✓ |
| 全面扫描替换 | 扫描整个项目包括 vendor | |

**User's choice:** 直接替换为 os.ReadFile（推荐）

---

## 接口抽象扩展

### Q1: 是否扩展接口

| Option | Description | Selected |
|--------|-------------|----------|
| 不扩展接口 | Phase 4 只做拆分和清理 | ✓ |
| 顺便扩展 downloader/taskstore 接口 | 在拆分时引入新接口 | |

**User's choice:** 不扩展接口（推荐）

---

## Import 管理与循环依赖

### Q1: Import 处理

| Option | Description | Selected |
|--------|-------------|----------|
| 同包拆分，无需额外 import | handler/ 内文件直接互调 | ✓ |
| 顺便规范 import 排序 | 检查每个文件的 import 列表 | |

**User's choice:** 同包拆分，无需额外 import（推荐）

---

## Claude's Discretion

无 — 所有决策均由用户明确选择。

## Deferred Ideas

None — discussion stayed within phase scope

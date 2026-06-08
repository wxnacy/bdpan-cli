# Phase 4: 代码重构 - Context

**Gathered:** 2026-06-08
**Status:** Ready for planning

<domain>
## Phase Boundary

拆分巨型文件（handler/file.go 1152行、terminal/bdpan.go 1604行），统一 config 初始化函数（5个重叠函数→1个），替换废弃 API（io/ioutil）。

**范围限制：** 不涉及新功能开发、安全改进（Phase 5）、依赖清理（Phase 5）、接口抽象扩展。

**Requirements:** REF-01, REF-02, REF-03, REF-04

**验收标准:**
- 单个文件不超过 500 行
- config 初始化函数减少到 2 个以内
- 无废弃 API 使用

</domain>

<decisions>
## Implementation Decisions

### file.go 拆分策略（REF-01）

- **D-01:** 按操作类型拆分为 4 个文件：handler.go（结构体+单例+工具~50行）、download.go（下载相关~500行）、upload.go（上传相关~200行）、manage.go（管理操作+查询~200行）
- **D-02:** download.go 保持单一文件，不进一步拆分（~500行在阈值边界内）
- **D-03:** FileHandler 结构体定义、GetFileHandler() 单例、NewFileHandler() 工厂方法放在 handler.go
- **D-04:** FormatPath() 和 PrintFileInfo() 无状态工具函数放在 handler.go 底部

### bdpan.go 拆分策略（REF-02）

- **D-05:** 按 Elm 架构拆分为 4 个文件：model.go（类型+结构体+状态存取~310行）、update.go（Init/Update/Listen*Msg 事件处理~440行）、view.go（View/Get*View 渲染~320行）、bdpan.go（工具+任务管理+消息发送~500行）
- **D-06:** bdpan.go 保持单一文件，不进一步拆分 Send*/Is*/Has*/Can* 方法（~500行在阈值边界内）
- **D-07:** 任务管理方法（AddTask/DoneTask/GetTaskByType 等）合并到现有 terminal/task.go（当前119行，合并后约320行）
- **D-08:** 最小化拆分原则：只移动 Elm 三件套和任务管理，Send* 和 Is*/Has*/Can* 留在 bdpan.go

### config 初始化统一（REF-03）

- **D-09:** 删除死代码：InitConfig、InitConfigByCode、ReInitConfig、FormatConfig 均无外部调用者，全部删除
- **D-10:** 保留唯一入口 Init(configFile string)，将 FormatConfig 的 ~/ 展开逻辑合并进 Init
- **D-11:** 同步更新 config_test.go 中可能引用被删除函数的测试
- **D-12:** 严格按 REF-03 范围执行，不清理 auth.go 中注释掉的 ReInitConfig 调用（属于 Phase 5）

### io/ioutil 替换（REF-04）

- **D-13:** 直接替换 terminal/fileContent.go:44 的 ioutil.ReadFile 为 os.ReadFile，只有一处使用

### 拆分顺序与依赖处理

- **D-14:** 执行顺序：file.go → bdpan.go → config（先拆有测试保护的 handler，再拆 terminal，最后清理 config）
- **D-15:** 拆分后立即运行 go test 确认现有测试全部通过，不新增测试（Phase 3 已有覆盖）
- **D-16:** 不改变任何函数的可见性（公开/私有），只移动代码位置，保持对外 API 完全不变
- **D-17:** 同包拆分，无需额外处理 import（handler/ 内文件直接互调，terminal/ 内文件直接互调）
- **D-18:** 每个需求（REF-01~04）独立一个 plan，可独立验证

### 不扩展范围

- **D-19:** 不为 downloader/taskstore 引入新接口（Phase 4 只做拆分和清理）
- **D-20:** 不处理 go.mod replace 指令和 TODO 注释清理（属于 Phase 5）

### Claude's Discretion

无 — 所有决策均由用户明确选择。

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### 项目架构与规范
- `.planning/codebase/ARCHITECTURE.md` — 系统分层架构、组件职责、数据流
- `.planning/codebase/CONVENTIONS.md` — 代码规范、命名规范、import 排序
- `.planning/codebase/CONCERNS.md` — 已知技术债务、巨型文件问题
- `.planning/codebase/STRUCTURE.md` — 目录布局、关键文件位置

### 需求与路线图
- `.planning/REQUIREMENTS.md` — REF-01, REF-02, REF-03, REF-04 需求定义
- `.planning/ROADMAP.md` — Phase 4 目标和验收标准
- `.planning/PROJECT.md` — 项目核心价值和约束（测试驱动重构）

### 关键源文件（需重构）
- `internal/handler/file.go` — 文件操作核心（1152行），需拆分为 handler.go/download.go/upload.go/manage.go
- `internal/terminal/bdpan.go` — 交互式终端核心（1604行），需拆分为 model.go/update.go/view.go/bdpan.go
- `internal/terminal/task.go` — 任务类型定义（119行），将合并任务管理方法
- `internal/config/config.go` — 配置初始化（5个重叠函数），需统一为单一 Init
- `internal/terminal/fileContent.go:44` — 唯一的 io/ioutil 使用点

### 测试文件（需同步验证）
- `internal/handler/file_test.go` — handler 测试（Phase 3 建立）
- `internal/handler/auth_test.go` — auth 测试（Phase 3 建立）
- `internal/config/config_test.go` — config 测试（需更新引用）

### Phase 3 决策参考
- `.planning/phases/03-测试覆盖提升/03-CONTEXT.md` — Mock 策略、接口抽象决策（D-03: FileService/AuthService 接口）

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/handler/service.go` — FileService/AuthService 接口定义（Phase 3 引入），拆分时保持接口一致
- `internal/handler/main_test.go` — 测试全局初始化（TestMain），拆分后测试自动继承
- `internal/terminal/task.go` — TaskType/TaskStatus/TaskBinding 类型定义，任务管理方法将合并到此

### Established Patterns
- **单例模式**: FileHandler 使用包级变量 + nil 检查（GetFileHandler()），拆分后单例定义移入 handler.go
- **Elm 架构**: BDPan 遵循 Model-Update-View 模式，拆分与架构天然对齐
- **同包拆分**: handler/ 和 terminal/ 内部文件同属一个 package，函数直接互调无 import 问题

### Integration Points
- `cmd/*.go` → `internal/handler/` — cmd 层调用 handler 公开方法，拆分不改变调用方式
- `cmd/root.go` → `internal/terminal/` — 启动交互式终端，拆分不改变 Terminal 接口
- `internal/config/config.go` — 被 cmd/initial/initApp.go 和 handler 调用，Init 函数签名不变

</code_context>

<specifics>
## Specific Ideas

- 用户明确要求"按操作类型拆分 file.go"，不使用功能域拆分
- 用户明确要求"按 Elm 架构拆分 bdpan.go"，不使用功能模块拆分
- 用户明确要求"删除死代码，保留单一 Init"，不保留 ReInitConfig
- 用户明确要求"最小化拆分"，不进一步拆分 download.go 和 bdpan.go
- 用户明确要求"不改变函数可见性"，只移动代码位置
- 用户明确要求"每个需求独立 plan"，不合并为单一 plan

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 4-代码重构*
*Context gathered: 2026-06-08*

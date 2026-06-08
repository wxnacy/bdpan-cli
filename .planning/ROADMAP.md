# Roadmap: bdpan-cli

**Created:** 2026-06-06
**Strategy:** 技术债务优先，持续改进

## Phase 1: 错误处理改进

**目标:** 消除 panic，提供友好的错误处理

**Requirements:** ERR-01, ERR-02, ERR-03

**关键任务:**

- 审计所有 panic 使用点
- 将 panic 改为 return error
- 在 cmd 层添加统一错误处理
- 修复拼写错误

**验收标准:**

- [x] 运行 `bdpan --help` 无 panic
- [x] 错误场景输出友好提示信息
- [x] 所有拼写错误已修复

**Plans:** 4/4 plans complete
Plans:
**Wave 1**

- [x] 01-01-PLAN.md — Model 层错误处理：消除 InitSqlite/GetDB panic，传播 error 到 model/taskstore/handler
- [x] 01-02-PLAN.md — Config 层与单例错误处理：消除 config.Get/GetRequest/task/downloader panic，修复拼写

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 01-03-PLAN.md — Cmd 层错误处理基础：修复 handleCmdErr、InitApp 返回 error、config.go 和 logger 错误处理

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 01-04-PLAN.md — Cmd 层 config 函数适配：cmd/log.go 和 cmd/clean.go 处理 config 函数 error

**Cross-cutting constraints:**

- 编译通过无错误
- 编译通过无错误 (per D-04)

---

## Phase 2: 日志规范统一

**目标:** 建立清晰的日志分层规范

**Requirements:** LOG-01, LOG-02, LOG-03

**关键任务:**

- 定义日志级别规范
- 替换 fmt.Printf 为 logger 函数
- 验证 --verbose 参数行为

**验收标准:**

- [ ] 用户输出与调试日志分离
- [ ] --verbose 控制调试日志显示
- [ ] 日志格式统一

**Plans:** 3/3 plans complete
Plans:
**Wave 1**

- [x] 02-01-PLAN.md — Logger 包改造 + Output 包创建：独立 logrus 实例、双 Formatter、Warnf、用户输出函数

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 02-02-PLAN.md — Cmd 层日志适配：--verbose 参数处理、fmt.Printf 替换为 output 包
- [x] 02-03-PLAN.md — Handler/Terminal 层日志替换：~40 处 fmt.Printf → output.*，~30 处 Infof → Debugf

---

## Phase 3: 测试覆盖提升

**目标:** 为核心模块添加单元测试

**Requirements:** TEST-01, TEST-02, TEST-03, TEST-04, TEST-05

**关键任务:**

- 为 handler 包添加测试（接口抽象 + 依赖注入 + 表驱动测试）
- 为 model 包添加测试（测试专用 SQLite + 表驱动测试）
- 为 taskstore 包添加测试（表驱动测试）
- 引入表驱动测试模式（testify/require + t.Run）
- 配置 GitHub Actions CI

**验收标准:**

- [ ] handler 包测试覆盖率 > 50%
- [x] model 包测试覆盖率 > 50%
- [x] taskstore 包测试覆盖率 > 50%
- [x] CI 自动运行测试

**Plans:** 4/4 plans complete
Plans:
**Wave 1**

- [x] 03-01-PLAN.md — Handler 接口抽象 + 依赖注入 + 全面表驱动测试
- [x] 03-04-PLAN.md — Handler 覆盖率提升：service 默认实现 + 模型交互 + 命令函数 + 复杂函数部分路径测试（gap closure）

**Wave 2** *(Wave 1 无文件依赖，可并行)*

- [x] 03-02-PLAN.md — Model 包测试辅助函数 + 表驱动测试
- [x] 03-03-PLAN.md — Taskstore 包表驱动测试 + GitHub Actions CI 配置

---

## Phase 4: 代码重构

**目标:** 拆分巨型文件，统一初始化逻辑

**Requirements:** REF-01, REF-02, REF-03, REF-04

**关键任务:**

- 拆分 file.go 为多个职责单一的文件
- 拆分 bdpan.go 为 model/update/view
- 统一 config 初始化入口
- 替换 io/ioutil

**验收标准:**

- [ ] 单个文件不超过 500 行
- [ ] config 初始化函数减少到 2 个以内
- [ ] 无废弃 API 使用

**Plans:** 4/4 plans complete
Plans:
**Wave 1**

- [x] 04-01-PLAN.md — 拆分 handler/file.go 为 handler.go + download.go + upload.go + manage.go

**Wave 2** *(Wave 1 无文件依赖，可并行执行)*

- [x] 04-02-PLAN.md — 拆分 terminal/bdpan.go 为 model.go + update.go + view.go + bdpan.go，任务管理合并到 task.go
- [x] 04-03-PLAN.md — 统一 config 初始化：删除死代码 InitConfig/InitConfigByCode/ReInitConfig/FormatConfig，保留唯一 Init

**Wave 3** *(Wave 2 无文件依赖，可并行执行)*

- [x] 04-04-PLAN.md — 替换 terminal/fileContent.go 中 io/ioutil.ReadFile 为 os.ReadFile

---

## Phase 5: 安全与依赖清理

**目标:** 提升安全性，清理依赖问题

**Requirements:** SEC-01, SEC-02, SEC-03, DEP-01, DEP-02, DEP-03

**关键任务:**

- 设置敏感文件权限为 0600
- 评估 SQLite 并发安全性
- 清理 go.mod 注释
- 清理 TODO 注释和死代码
- 评估 CGO 依赖替代方案

**验收标准:**

- [ ] access.json 权限为 0600
- [ ] 无注释掉的 replace 指令
- [ ] 无遗留 TODO 注释

**Plans:** 2/2 plans complete
Plans:
**Wave 1**

- [x] 05-01-PLAN.md — 敏感文件权限加固（SEC-01, SEC-02）+ SQLite 并发安全性注释加强（SEC-03）
- [x] 05-02-PLAN.md — go.mod 清理（DEP-01）+ TODO 清理与帮助文档补充（DEP-02）+ CGO 依赖评估文档（DEP-03）

---

## 里程碑

| 里程碑 | 阶段 | 预期完成 |
|--------|------|----------|
| 稳定性基础 | Phase 1 + 2 | 持续改进 |
| 质量保障 | Phase 3 | 持续改进 |
| 代码健康 | Phase 4 + 5 | 持续改进 |

---
*路线图创建: 2026-06-06*
*最后更新: 2026-06-08 Phase 5 Plans created*

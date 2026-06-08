# Phase 5: 安全与依赖清理 - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-06-08
**Phase:** 5-安全与依赖清理
**Areas discussed:** 文件权限策略, SQLite 并发安全, CGO 依赖评估, TODO 清理策略

---

## 文件权限策略

### Q1: 对于已存在的 access.json/credential.json 文件（权限可能是 0644），怎么处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 仅修改写入权限 | 只改写入时的 permission bits（0644 → 0600），最简单，新建文件立即生效 | ✓ |
| 写入 + 启动时修复 | 写入时用 0600，同时启动时检测已有文件权限并自动修复（chmod） | |
| 全面防护 | 写入 0600 + 启动修复 + 检查目录权限（确保 .local/share/bdpan/ 也是 0700） | |

**User's choice:** 仅修改写入权限
**Notes:** 保持最小化变更，不处理已有文件

### Q2: 实现方式：直接改 permission bits 还是提取一个安全写入函数？

| Option | Description | Selected |
|--------|-------------|----------|
| 直接改常量 | 直接把 0o644 改成 0o600，两行代码改动，最小化变更 | ✓ |
| 提取工具函数 | 定义一个 secureWriteFile(path, data) 工具函数，统一处理敏感文件写入 | |

**User's choice:** 直接改常量
**Notes:** 最小化变更，不引入新函数

### Q3: 文件权限这块还有什么想补充的吗？

| Option | Description | Selected |
|--------|-------------|----------|
| 没有其他安全需求 | go.mod replace 指令删除、TODO 清理都属于这个 phase，不需要额外操作 | ✓ |
| 有补充 | 还有其他安全相关的点想讨论 | |

**User's choice:** 没有其他安全需求
**Notes:** 日志文件权限、数据库文件权限不在本次范围内

---

## SQLite 并发安全

### Q4: SQLite check_same_thread=false 在 CLI 场景下风险较低。你想怎么处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 保持现状 + 文档说明 | 当前 WAL + busy_timeout 已经足够，CLI 工具并发写入场景有限，加个注释说明即可 | ✓ |
| 加互斥锁保护 | 在 model 包中加 sync.Mutex 保护写操作，确保串行化 | |
| 替换为纯 Go SQLite | 将 go-sqlite3 替换为 modernc.org/sqlite（纯 Go），同时解决 CGO 依赖问题 | |

**User's choice:** 保持现状 + 文档说明
**Notes:** CLI 工具不是长期运行服务，并发风险低

### Q5: 文档说明的详细程度？

| Option | Description | Selected |
|--------|-------------|----------|
| 加强现有注释 | 在 config.go 的 GetDBFile 函数中加强 WAL + busy_timeout 的注释，说明为什么 check_same_thread=false 在 CLI 场景下安全 | ✓ |
| 简单注释就行 | 在代码中添加安全说明即可，不需要额外文档 | |

**User's choice:** 加强现有注释
**Notes:** 需要在 GetDBFile 函数中详细说明安全性依据

---

## CGO 依赖评估

### Q6: go-sqlite3 需要 CGO，但 GoReleaser 用 CGO_ENABLED=0 构建。你想怎么处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 切换到 modernc.org/sqlite | modernc.org/sqlite 是纯 Go 实现，无需 CGO，但需要验证 GORM 兼容性、性能、迁移成本 | |
| 保持现状 + 文档说明 | 保持 go-sqlite3，文档化 CGO 依赖和构建要求，不改变技术栈 | |
| 仅评估不实施 | 在本次 phase 中只记录评估结论，具体替换留到 v2 的 ARCH-03 | ✓ |

**User's choice:** 仅评估不实施
**Notes:** 记录评估结论（modernc.org/sqlite 兼容性、GORM 驱动切换方案、风险点），供后续 phase 参考

---

## TODO 清理策略

### Q7: 5 处 TODO 怎么处理？

| Option | Description | Selected |
|--------|-------------|----------|
| 逐一评估后处理 | 逐一读取上下文，确认是否可删除或需要保留，确保不误删有效逻辑 | ✓ |
| 全部删除 | 直接删除所有 TODO 注释行，快速清理 | |

**User's choice:** 逐一评估后处理
**Notes:** 需要逐一检查每个 TODO 的上下文

### Q8: 3 处"更新帮助文档"的 TODO——需要在本次 phase 中实际补充文档吗？

| Option | Description | Selected |
|--------|-------------|----------|
| 只删 TODO 注释，不写文档 | 这些 TODO 涉及帮助文档更新，如果文档不存在就直接删除 TODO 注释，不新增文档 | |
| 顺便补充帮助文档 | 顺便为相关命令补充简要的帮助文档 | ✓ |

**User's choice:** 顺便补充帮助文档
**Notes:** 对于 filelist、fileContent、input 相关命令，补充简要帮助文本

---

## Claude's Discretion

无 — 所有决策均由用户明确选择。

## Deferred Ideas

- CGO 依赖替换（modernc.org/sqlite）— v2 ARCH-03
- 已有敏感文件权限自动修复 — 后续改进
- 目录权限检查 — 后续改进

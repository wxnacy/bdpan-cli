# Milestones: bdpan-cli

## v1.2 命令增强 (Shipped: 2026-06-08)

**Phases completed:** 2 phases, 5 plans, 11 tasks

**Key accomplishments:**

- logout 命令实现：Cobra 命令定义、huh 确认提示、access.json 删除、AuthHandler 重置、Pan/User 数据库清理，配套 6 个单元测试
- CmdLogout 增加登录状态前置检查：access.json 不存在时显示"未登录状态"警告并退出
- boombuler/barcode 本地 QR 码生成 + --width 参数化宽度控制 + termui 死代码清理
- Unicode 半块字符 QR 渲染（4 倍密度）+ lipgloss.Place 固定布局消除倒计时偏移
- Kitty Graphics Protocol 终端图片渲染，支持 Kitty/iTerm2/半块字符三级降级链，解决二维码过小无法扫描问题

---

## v1.1 构建优化 (Shipped: 2026-06-08)

**Phases completed:** 3 phases, 3 plans, 6 tasks

**Key accomplishments:**

- glebarez/sqlite 纯 Go 驱动替换 mattn/go-sqlite3 CGO 驱动，DSN 清理，CGO_ENABLED=0 构建验证通过
- chroma v1 import 替换为 v2，go.mod 清理 v1 依赖，v2 升级为 direct 依赖，新增语法高亮单元测试
- sponge 框架移除：Show() 改用 yaml.Marshal 实现，go.mod 清理掉整个 sponge 依赖树

---

## v1.0 技术债务清理

**Status:** ✅ SHIPPED 2026-06-08
**Phases:** 1-5 (17 plans)
**Tag:** v1.0

百度网盘 CLI 工具首轮质量提升里程碑。

**Delivered:**

- 消除 9 处 panic，统一 cmd 层错误处理
- 建立日志分层规范，~70 处日志输出统一
- handler/model/taskstore 包测试覆盖，GitHub Actions CI
- 巨型文件拆分（file.go 1152行→4文件，bdpan.go 1604行→5文件）
- config 初始化统一为 Init() 唯一入口
- 敏感文件权限加固为 0600，废弃 API 清除

**Requirements:** 21/21 complete (100%)

**Archive:** `.planning/milestones/v1.0-ROADMAP.md`, `.planning/milestones/v1.0-REQUIREMENTS.md`

---
*Created: 2026-06-08*

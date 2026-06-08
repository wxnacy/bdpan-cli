# Phase 6: SQLite 驱动替换 - Discussion Log

**Date:** 2026-06-08

## Discussion Summary

### Area 1: 驱动选择
- **Options:** glebarez/sqlite, gorm.io/driver/sqlitecs, 直接 modernc.org/sqlite
- **User's Choice:** glebarez/sqlite (推荐)
- **Rationale:** 社区活跃，API 与当前驱动最接近，改动最小

### Area 2: 数据库兼容性
- **Options:** 直接兼容, 加迁移检查, 不用管
- **User's Choice:** 你决定
- **Resolution:** 直接兼容，modernc.org/sqlite 能读取 mattn 创建的数据库

### Area 3: DSN 参数
- **Options:** 清理, 保持不变
- **User's Choice:** 清理 (推荐)
- **Rationale:** 移除 mattn 专用的 check_same_thread=false，保留其他有效参数

## Decisions Captured
1. 使用 glebarez/sqlite 替换 gorm.io/driver/sqlite
2. 清理 DSN 参数，移除 check_same_thread=false
3. 直接兼容现有数据库文件，无需迁移
4. 复用现有测试，新增构建时间验证

---
*Discussion log: 2026-06-08*

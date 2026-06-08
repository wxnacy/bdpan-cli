---
phase: 8
slug: sponge
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-06-08
---

# Phase 8 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go 标准 `testing` 包 |
| **Config file** | 无（Go 原生） |
| **Quick run command** | `go test ./internal/config/ -v -run TestShow` |
| **Full suite command** | `go test ./... -v` |
| **Estimated runtime** | ~10 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/config/ -v`
- **After every plan wave:** Run `go test ./... -v`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 10 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 08-01-01 | 01 | 1 | R3 | — | N/A | unit | `go test ./internal/config/ -v -run TestShow` | ❌ W0 | ⬜ pending |
| 08-01-02 | 01 | 1 | R3 | — | N/A | unit | `go test ./internal/config/ -v -run TestShowHidden` | ❌ W0 | ⬜ pending |
| 08-01-03 | 01 | 1 | R3 | — | N/A | build | `go build ./...` + grep go.mod | ✅ | ⬜ pending |
| 08-01-04 | 01 | 1 | R3 | — | N/A | regression | `go test ./... -v` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/config/bdpan-cli_test.go` — 覆盖 R3 的 Show() 函数测试（可选）

*If none: "Existing infrastructure covers all phase requirements."*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|

*All phase behaviors have automated verification.*

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 10s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending

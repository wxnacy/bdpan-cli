---
phase: 10
slug: qr-optimization
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-06-08
---

# Phase 10 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go testing (标准库) |
| **Config file** | none — 使用 `go test` |
| **Quick run command** | `go test ./internal/qrcode/ -v -count=1` |
| **Full suite command** | `go test ./... -count=1` |
| **Estimated runtime** | ~5 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/qrcode/ -v -count=1`
- **After every plan wave:** Run `go test ./... -count=1`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 5 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 10-01-01 | 01 | 1 | LOGIN-03 | — | N/A | unit | `go test ./internal/qrcode/ -run TestShowQRCodeFromText -v` | ❌ W0 | ⬜ pending |
| 10-01-02 | 01 | 1 | LOGIN-01 | — | N/A | unit | `go test ./internal/qrcode/ -run TestResolveTargetWidth -v` | ❌ W0 | ⬜ pending |
| 10-01-03 | 01 | 1 | LOGIN-02 | — | N/A | unit | `go test ./internal/qrcode/ -run TestResolveTargetWidth -v` | ❌ W0 | ⬜ pending |
| 10-01-04 | 01 | 1 | LOGIN-04 | — | N/A | unit | `go test ./internal/qrcode/ -run TestClampWidth -v` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/qrcode/qrcode_test.go` — 需新增 `TestShowQRCodeFromText`、`TestResolveTargetWidth`、`TestClampWidth` 测试
- [ ] 现有测试 `TestImageToStringContainsANSIBlocks` 和 `TestCalcQRCodeScaleHeightLimit` 需更新以适配参数化后的 `imageToString` 签名

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| 二维码在手机扫码器上可识别 | LOGIN-03 | 需真实手机扫码验证 | 运行 `bdpan login`，用百度 APP 扫码 |
| 二维码在不同终端宽度下显示正常 | LOGIN-02 | 需调整终端窗口大小 | 调整终端宽度 40-200 列，观察二维码适配 |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 5s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending

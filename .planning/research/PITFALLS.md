# Pitfalls Research

**Domain:** 百度网盘 CLI — 优化 login 二维码显示 + 新增 logout 命令
**Researched:** 2026-06-08
**Confidence:** HIGH

## Critical Pitfalls

### Pitfall 1: 二维码图片下载 + ANSI 转换链路脆弱

**What goes wrong:**
当前实现通过 HTTP 下载百度服务器返回的二维码图片（`QrcodeURL`），再用 `imageToString` 转为 ANSI 背景色块。这条链路有多个断裂点：下载超时、图片格式不兼容、二值化阈值（固定 140）对不同图片效果差异大。用户反馈"大小合适但扫不出来"，根因往往不是大小，而是转换后的黑白对比度或模块边界不清晰。

**Why it happens:**
开发者倾向于直接复用百度返回的 `qrcode_url` 图片，认为"图片转字符"是简单操作。但实际上 PNG 图片可能包含抗锯齿灰度边缘，固定阈值二值化会把这些灰度归为黑或白，导致模块边界模糊，扫码器无法识别定位图案。

**How to avoid:**
- 方案 A（推荐）：用 Go 库（如 `skip2/go-qrcode` 或 `boombuler/barcode`）直接从文本生成二维码，跳过 HTTP 下载环节。百度 `GetDeviceCodeRes` 返回的 `VerificationURL` 或拼接出的完整 URL 可以直接作为 QR 文本。
- 方案 B：保留下载图片方案，但增加自适应阈值（Otsu 算法）替代固定阈值 140，并对图片做预处理（去抗锯齿、锐化边缘）。
- 无论哪种方案，都必须保留 4 模块静区（quiet zone），当前代码已正确实现。

**Warning signs:**
- 在浅色终端主题下二维码背景与终端背景融为一体
- 手机扫码器提示"无法识别二维码"但肉眼能看到图案
- 不同终端（iTerm2/Alacritty/VS Code 终端）表现不一致

**Phase to address:**
Phase 1（优化 login 命令二维码显示）— 核心问题，必须在该阶段解决

---

### Pitfall 2: 终端字符宽高比导致二维码变形

**What goes wrong:**
当前 `imageToString` 每个模块输出两个空格（`"  "`），假设终端字符宽高比约为 1:2（即一个字符的高度约等于两个字符的宽度）。但不同终端字体（等宽字体 vs 非等宽字体）、不同字号、不同行距设置都会改变实际宽高比。二维码变形后扫码器无法识别。

**Why it happens:**
开发者在自己的终端上测试通过，认为"两个空格就够了"。但实际上：
- iTerm2 默认行距 1.0 时接近 1:2，但行距 1.2 时就变形了
- VS Code 终端的行高与字体大小不完全成比例
- SSH 远程终端的宽高比更不可控

**How to avoid:**
- 使用 Unicode 半块字符（`▀`/`▄`）可以在一个字符位置内渲染两行模块，更接近方形
- 或者使用 `term.GetSize` 获取终端像素尺寸和字符尺寸，动态计算每个模块应输出的字符数
- 最简方案：提供 `--qr-width` 参数让用户自行调整，同时记录默认值在常见终端下已验证

**Warning signs:**
- 二维码看起来"扁"或"窄"（明显不是正方形）
- 同一个二维码在不同终端里扫描成功率差异大

**Phase to address:**
Phase 1（优化 login 命令二维码显示）

---

### Pitfall 3: logout 命令未加入 root.go 登录白名单

**What goes wrong:**
`root.go` 的 `Run` 函数中有一个白名单检查，只有 `login`、`log`、`config` 三个命令可以跳过登录检查。新增的 `logout` 命令如果不在白名单中，用户在 token 过期后执行 `bdpan logout` 会先看到"请先登录"或"登录过期"提示，无法正常执行 logout。

**Why it happens:**
开发者在 `cmd/logout.go` 中注册了命令，但忘记修改 `root.go` 中的白名单数组。测试时因为 token 未过期所以通过，但实际用户场景（token 已过期想 logout 清理状态）会失败。

**How to avoid:**
在 `cmd/root.go` 第 72-76 行的 `tools.ArrayContainsString` 调用中加入 `"logout"`：
```go
if !tools.ArrayContainsString([]string{
    "login",
    "log",
    "config",
    "logout",  // 必须加入
}, cmd.Use) {
```

**Warning signs:**
- 手动测试时用已过期的 token 执行 `bdpan logout`，观察是否被拦截
- 代码审查时检查 `root.go` 白名单是否包含新命令

**Phase to address:**
Phase 2（新增 logout 命令）— 必须在该阶段同步修改

---

### Pitfall 4: logout 后单例状态残留

**What goes wrong:**
`handler` 包的 `authHandler` 是包级单例变量（`var authHandler *AuthHandler`）。logout 清除了 `access.json` 文件后，如果不清除内存中的单例，同进程内后续操作仍可能使用旧 token。虽然 CLI 是单命令进程不太会遇到，但交互式终端模式下可能复用进程。

**Why it happens:**
开发者只关注文件清理（删除 access.json），忽略了内存状态。`config` 包也有类似问题 — `config.go` 中的 `initOnce sync.Once` 意味着 `Init()` 只执行一次，logout 后如果不清除 config 状态，`GetAccessToken()` 可能返回缓存的旧值。

**How to avoid:**
- logout handler 中必须重置 `authHandler = nil`
- 考虑在 `config` 包中增加 `ResetAccess()` 函数，清除内存中的 access 缓存
- logout 完成后输出明确提示，引导用户重新 login

**Warning signs:**
- logout 后不重新 login 直接执行其他命令，检查是否报"请先登录"
- 交互式终端中 logout 后执行 `ls`（list 命令），观察行为

**Phase to address:**
Phase 2（新增 logout 命令）

---

### Pitfall 5: logout 清理范围不完整

**What goes wrong:**
logout 只删除 `access.json`，但没有清理：
1. 数据库中的用户数据（`Pan` 表、`User` 表）
2. 缓存目录中的文件列表缓存
3. `authHandler` 单例中的内存 token

导致 logout 后重新用不同账号 login，看到的还是旧账号的数据。

**Why it happens:**
开发者认为 logout 只需要清除 token，但 bdpan-cli 的设计中 `access.json` 存储的是 token，数据库存储的是用户数据和配额信息。如果不清数据库，新登录用户会看到旧用户的配额数据（通过 `GetPanFromDB`）。

**How to avoid:**
logout 应该执行以下清理：
1. 删除 `access.json`（必须）
2. 重置 `authHandler = nil`（必须）
3. 清空数据库中的 `Pan` 和 `User` 记录（推荐，避免数据混淆）
4. 清空缓存目录（可选，可以通过 `bdpan clean` 手动执行）
5. 不删除 `credential.json`（保留 AppID/AppKey，避免重新输入）

**Warning signs:**
- 用账号 A login，logout，用账号 B login，执行 `bdpan config` 检查配额信息是否是账号 B 的
- 检查数据库文件是否还有旧数据

**Phase to address:**
Phase 2（新增 logout 命令）

---

### Pitfall 6: 二维码大小参数硬编码，无法适配不同终端

**What goes wrong:**
当前 `ShowQRCodeWithCallback` 不接受大小参数，`imageToString` 中的目标宽度硬编码为 80 列，`detectQRMaxRows` 的 `reservedRows` 硬编码为 10。在小终端（如嵌入式终端、分屏后半宽终端）中二维码可能超出屏幕，在大终端（4K 显示器）中可能太小。

**Why it happens:**
开发者在标准 80x24 终端中测试，认为"80 列是标准宽度"。但现代终端使用场景多样：
- tmux 分屏后终端宽度可能只有 40-60 列
- 4K 显示器终端宽度可能超过 200 列
- SSH 远程终端尺寸不确定

**How to avoid:**
- 使用 `term.GetSize` 获取实际终端宽度，替代硬编码 80
- 提供 `--qr-size` 全局参数或 `BDPAN_QR_SIZE` 环境变量让用户覆盖
- 设置合理的最小/最大限制（最小 20 列，最大 120 列）

**Warning signs:**
- 在 tmux 分屏模式下执行 `bdpan login`，二维码是否完整显示
- 在全屏 4K 终端中二维码是否过于模糊（模块太大）

**Phase to address:**
Phase 1（优化 login 命令二维码显示）

---

### Pitfall 7: 百度 QR Code URL 可能返回非图片内容

**What goes wrong:**
`downloadAndConvertQRCode` 直接对 `QrcodeURL` 发起 HTTP GET，但百度服务器可能返回：
- 302 重定向（`http.Get` 会自动跟随，但可能跳转到需要认证的页面）
- 非 200 状态码（如 403/404）
- 非图片内容（如 HTML 错误页面）

当前代码只检查了 `http.Get` 和 `image.Decode` 的错误，但没有检查 HTTP 状态码。

**Why it happens:**
开发者假设百度 API 始终返回有效的图片 URL，但网络环境（代理、防火墙）或 API 变更可能导致异常响应。

**How to avoid:**
- 在 `downloadAndConvertQRCode` 中检查 `resp.StatusCode != http.StatusOK`
- 设置 HTTP 超时（如 10 秒），避免长时间等待
- 考虑 fallback：如果下载失败，直接用 `VerificationURL` 文本生成本地二维码

**Warning signs:**
- 在企业网络环境下执行 login，观察是否超时或报错
- 模拟网络断开场景，检查错误信息是否友好

**Phase to address:**
Phase 1（优化 login 命令二维码显示）

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| 固定阈值 140 二值化 | 实现简单，代码量少 | 不同图片/终端主题下扫码率下降 | 仅在 MVP 验证阶段 |
| 硬编码终端宽度 80 | 无需获取终端尺寸 | 小终端溢出，大终端浪费空间 | 仅在标准终端测试阶段 |
| 只清理 access.json | logout 实现最快 | 旧数据残留，换账号登录异常 | 仅在初期验证 logout 流程 |
| 不重置单例状态 | 少写几行代码 | 交互式终端中状态不一致 | 永远不可接受 |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| 百度 QR Code URL | 直接下载不检查状态码 | 检查 StatusCode，设置超时，fallback 到本地生成 |
| bubbletea TUI | 外部 goroutine 发消息时程序已退出 | 使用 buffered channel，发送前检查 context |
| term.GetSize | 不处理 error（管道/CI 环境无终端） | error 时使用默认值，保证非交互环境不崩溃 |
| ANSI 转义序列 | 不发送 reset 序列 | 每行末尾必须 `\x1b[0m`，避免污染后续输出 |

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| HTTP 下载二维码无超时 | login 命令在网络异常时挂起 | 设置 10 秒 HTTP 超时 | 企业代理/防火墙环境 |
| bubbletea 程序未正确退出 | 终端状态异常（如光标隐藏） | 确保 `defer ui.Close()` 和 `tea.Quit` | 异常退出路径 |
| 数据库清理用 DELETE * | logout 慢（数据量大时） | 用 TRUNCATE 或 DROP+CREATE | 数据库记录超过 10 万条 |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| logout 不删除 access.json | token 泄露，他人可冒用 | 必须删除文件，不仅是清空内容 |
| credential.json 权限不正确 | AppKey/SecretKey 泄露 | 保持 0600 权限（当前已正确） |
| 二维码 URL 包含敏感参数 | token/device_code 通过 URL 泄露 | 确认 QrcodeURL 不含 token，仅含公开验证 URL |

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| logout 无确认提示 | 用户误操作丢失登录状态 | 提示"确定要登出吗？(y/N)"，或用 `--yes` 跳过 |
| logout 后无引导 | 用户不知道下一步该做什么 | 输出"已登出，重新登录请执行: bdpan login" |
| 二维码在小终端中截断 | 用户看不到完整二维码，无法扫码 | 动态检测终端尺寸，自动缩小或提示用户放大终端 |
| 二维码倒计时无进度感 | 用户不知道剩余时间，焦虑等待 | 当前已有倒计时提示（已正确实现） |

## "Looks Done But Isn't" Checklist

- [ ] **二维码显示:** 在 iTerm2/Alacritty/VS Code Terminal 三种终端中都测试过扫码
- [ ] **二维码显示:** 在浅色和深色终端主题下都测试过对比度
- [ ] **二维码显示:** 在 tmux 分屏模式下测试过（宽度可能只有 40-60 列）
- [ ] **二维码显示:** 在 SSH 远程终端中测试过（延迟+不同终端模拟器）
- [ ] **logout 命令:** token 过期状态下执行 logout 不被拦截
- [ ] **logout 命令:** logout 后重新 login 用不同账号，数据不混淆
- [ ] **logout 命令:** logout 后 `bdpan config` 不显示旧用户信息
- [ ] **logout 命令:** 交互式终端中 logout 后状态正确
- [ ] **logout 命令:** `--yes` 参数跳过确认提示
- [ ] **错误处理:** 网络断开时 login 二维码显示的错误信息友好

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| 二维码扫不出来 | LOW | 降低 threshold、增加 quiet zone、改用本地生成方案 |
| logout 后数据残留 | LOW | 补充数据库清理逻辑，重置单例 |
| 终端变形二维码 | MEDIUM | 引入 Unicode 半块字符渲染或动态宽高比计算 |
| root.go 白名单遗漏 | LOW | 加入 "logout"，1 分钟修复 |
| HTTP 下载超时 | MEDIUM | 增加超时+fallback 到本地 QR 生成 |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| 二维码下载+转换链路脆弱 | Phase 1 | 用不同网络环境测试 login，确认二维码可扫 |
| 终端字符宽高比变形 | Phase 1 | 在 3 种以上终端中测试扫码成功率 |
| root.go 白名单遗漏 | Phase 2 | 用过期 token 执行 logout，确认不被拦截 |
| logout 后单例残留 | Phase 2 | logout 后执行其他命令，确认报"请先登录" |
| logout 清理范围不完整 | Phase 2 | 换账号 login 后检查数据是否混淆 |
| 二维码大小硬编码 | Phase 1 | 在 tmux 分屏和全屏终端中分别测试 |
| QR Code URL 异常响应 | Phase 1 | 断网环境执行 login，确认错误信息友好 |

## Sources

- 当前项目 `internal/qrcode/qrcode.go` 实现分析
- 当前项目 `internal/handler/auth.go` 登录流程分析
- 当前项目 `cmd/root.go` 命令白名单机制分析
- 当前项目 `internal/config/access.go` 和 `credential.go` 数据模型分析
- Go 终端二维码库 `skip2/go-qrcode` 和 `mdp/qrterminal` 最佳实践
- QR Code 规范 ISO/IEC 18004 静区（quiet zone）要求：最少 4 模块

---
*Pitfalls research for: bdpan-cli v1.2 — 优化 login 二维码显示 + 新增 logout 命令*
*Researched: 2026-06-08*

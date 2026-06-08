package qrcode

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/dolmen-go/kittyimg"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"golang.org/x/term"
)

func CreateQRCodeImage(text string, size int, filename string) error {
	scaleW := size
	scaleH := size
	// 生成二维码
	qrCode, err := qr.Encode(text, qr.M, qr.Auto)
	if err != nil {
		return err
	}

	// 可选：调整二维码的大小
	qrCode, err = barcode.Scale(qrCode, scaleW, scaleH)
	if err != nil {
		return err
	}

	// 创建图像文件
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// 编码为PNG并保存到文件
	err = png.Encode(file, qrCode)
	if err != nil {
		return err
	}
	return nil
}


// ANSI 背景色常量。
// 设计说明：
// - 使用显式背景色避免依赖用户终端主题（深色/浅色）
// - 每个模块渲染为两个空格，保证宽高比例更接近正方形
const (
	ansiReset = "\x1b[0m"
	ansiBlack = "\x1b[40m  "
	ansiWhite = "\x1b[47m  "
)

// Unicode 半块字符常量（用于高密度二维码渲染）。
// 设计说明：
// - 每个模块占 1 个字符宽度（相比 ANSI 方案的 2 字符，密度提升 2 倍）
// - 每次处理 2 行像素，用半块字符编码上下两行（垂直密度再提升 2 倍）
// - 总体密度相比 ANSI 背景色块方案提升 4 倍
// - 不依赖 ANSI 颜色转义序列，纯 Unicode 字符，终端兼容性极高
const (
	halfBlockUpper = "▀" // U+2580 上半块：上黑下白
	halfBlockLower = "▄" // U+2584 下半块：上白下黑
	fullBlock      = "█" // U+2588 全块：上下都黑
	space          = " " // 空格：上下都白
)

// imageProtocol 终端图片协议类型。
//
// 设计说明：
// - Kitty Graphics Protocol：Ghostty、Kitty、WezTerm 等现代终端支持
// - iTerm2 Inline Images：iTerm2、Rio 等终端支持
// - protocolNone：不支持图片协议，降级到字符渲染
type imageProtocol int

const (
	protocolNone  imageProtocol = iota // 不支持图片协议
	protocolKitty                      // Kitty Graphics Protocol
	protocolIterm2                     // iTerm2 Inline Images
)

// detectImageProtocol 检测当前终端支持的图片协议。
//
// 检测优先级：
// 1. Kitty 协议：KITTY_WINDOW_ID、TERM 含 ghostty、TERM_PROGRAM=ghostty/wezterm
// 2. iTerm2 协议：LC_TERMINAL=iTerm2、TERM_PROGRAM=iTerm.app/rio
// 3. 不支持：返回 protocolNone
//
// 设计说明：
// - 基于环境变量检测，无需发送终端查询序列
// - Ghostty 和 WezTerm 同时支持 Kitty 协议
// - iTerm2 和 Rio 使用 iTerm2 Inline Images 协议
func detectImageProtocol() imageProtocol {
	// Kitty 协议检测
	if os.Getenv("KITTY_WINDOW_ID") != "" {
		return protocolKitty
	}
	term := os.Getenv("TERM")
	termProg := os.Getenv("TERM_PROGRAM")
	if strings.Contains(term, "ghostty") || termProg == "ghostty" {
		return protocolKitty
	}
	if termProg == "wezterm" {
		return protocolKitty
	}

	// iTerm2 协议检测
	if os.Getenv("LC_TERMINAL") == "iTerm2" {
		return protocolIterm2
	}
	if termProg == "iTerm.app" {
		return protocolIterm2
	}
	if termProg == "rio" {
		return protocolIterm2
	}

	return protocolNone
}

// generateQRCodeImage 从文本生成 QR 码图片。
//
// 参数：
// - text: QR 码内容（通常是登录 URL）
// - size: 图片像素尺寸（正方形），<= 0 时使用默认尺寸
//
// 返回：
// - image.Image: 生成的 QR 码图片
// - error: 生成失败时返回错误
func generateQRCodeImage(text string, size int) (image.Image, error) {
	qrCode, err := qr.Encode(text, qr.M, qr.Auto)
	if err != nil {
		return nil, err
	}
	if size > 0 {
		qrCode, err = barcode.Scale(qrCode, size, size)
		if err != nil {
			return nil, err
		}
	}
	return qrCode, nil
}

// clearTerminalImages 清理终端中所有图片（Kitty 协议）。
//
// 设计说明：
// - 程序退出前调用，释放终端内存
// - 使用 a=D 删除所有图片（包括不可见的）
// - 删除后输出空行，将光标推到新行起始位置，避免后续日志错乱
// - Kitty 图片占用虚拟行空间，删除后需要显式换行重置光标
func clearTerminalImages() {
	// 删除所有 Kitty 图片
	fmt.Print("\x1b_Ga=D\x1b\\")
	// 换行将光标推到新行起始，消除 Kitty 图片虚拟空间导致的列偏移
	fmt.Print("\n")
}

// displayIterm2Image 使用 iTerm2 协议显示图片。
//
// iTerm2 协议格式：\x1b]1337;File=inline=1;size=<size>:<base64>\a
//
// 设计说明：
// - 将图片编码为 PNG 后 base64 传输
// - iTerm2 协议不需要分块传输
func displayIterm2Image(img image.Image) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
	fmt.Printf("\x1b]1337;File=inline=1;size=%d:%s\a", buf.Len(), encoded)
	return nil
}

// qrModel 是用于二维码展示的 bubbletea Model
//
// 设计说明：
// - 使用 bubbletea 的 Model-Update-View 架构实现响应式 UI
// - 支持实时倒计时、用户交互（q/Ctrl+C取消）、外部登录成功通知
// - 状态机设计：正常显示 -> 登录成功/用户取消/超时 -> 退出
// - 使用 lipgloss.Place 固定布局，防止倒计时文字上下偏移
// - 处理 WindowSizeMsg 实现终端 resize 自适应
//
// 字段说明：
// - qrCode: 二维码的字符串表示（使用半块字符渲染）
// - remaining: 剩余倒计时秒数
// - totalTime: 总倒计时时间（用于计算进度）
// - quitting: 是否正在退出（控制 View 渲染）
// - interrupted: 用户是否主动取消（按 q/Ctrl+C/Esc）
// - loginDone: 是否登录成功（外部通知）
// - timeout: 是否倒计时结束超时
// - width: 终端宽度（通过 WindowSizeMsg 更新）
// - height: 终端高度（通过 WindowSizeMsg 更新）
type qrModel struct {
	qrCode      string
	remaining   int
	totalTime   int
	quitting    bool
	interrupted bool
	loginDone   bool
	timeout     bool
	width       int // 终端宽度
	height      int // 终端高度
}

// tickMsg 每秒触发一次的倒计时消息
type tickMsg time.Time

// loginSuccessMsg 外部发送的登录成功通知消息
type loginSuccessMsg struct{}

// Init 初始化 bubbletea Model，启动倒计时
func (m qrModel) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
	)
}

// tickCmd 创建一个每秒触发的倒计时命令
func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Update 处理各种消息并更新 Model 状态
func (m qrModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			m.interrupted = true
			return m, tea.Quit
		}

	case tickMsg:
		m.remaining--
		logger.Infof("二维码倒计时 %d", m.remaining)
		if m.remaining <= 0 {
			m.quitting = true
			m.timeout = true
			return m, tea.Quit
		}
		return m, tickCmd()

	case loginSuccessMsg:
		m.loginDone = true
		m.quitting = true
		return m, tea.Quit
	}

	return m, nil
}

// View 渲染当前 UI 界面。
//
// 设计说明：
// - 退出状态直接返回单行文字，不需要固定布局
// - 正常状态使用 lipgloss.Place 固定到终端尺寸，防止倒计时文字偏移
// - width/height 初始为 0 时回退到非 Place 渲染（兼容早期启动阶段）
func (m qrModel) View() string {
	if m.quitting {
		if m.interrupted {
			return lipgloss.NewStyle().
				Foreground(lipgloss.Color("196")).
				Render("登录已取消\n")
		}
		if m.loginDone {
			return lipgloss.NewStyle().
				Foreground(lipgloss.Color("46")).
				Bold(true).
				Render("✓ 登录成功！\n")
		}
		if m.timeout {
			return lipgloss.NewStyle().
				Foreground(lipgloss.Color("214")).
				Render("登录超时，请重试\n")
		}
		return ""
	}

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("63")).
		Bold(true).
		Align(lipgloss.Center)

	// 不再绘制边框，避免装饰元素影响手机扫码识别
	qrStyle := lipgloss.NewStyle().
		Align(lipgloss.Center)

	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("214")).
		Align(lipgloss.Center)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Align(lipgloss.Center)

	// 组装内容区域：标题、二维码、倒计时提示、帮助文字
	content := lipgloss.JoinVertical(lipgloss.Center,
		titleStyle.Render("BDPan 登录"),
		qrStyle.Render(m.qrCode),
		hintStyle.Render(fmt.Sprintf("请使用百度网盘APP扫描二维码登录 (倒计时: %d秒)", m.remaining)),
		helpStyle.Render("按 q 或 Ctrl+C 取消"),
	)

	// 使用 lipgloss.Place 固定到终端尺寸，防止倒计时文字偏移
	// width/height 初始为 0 时回退到直接返回 content
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			content,
		)
	}

	return content
}

// ShowQRCodeWithLipgloss 使用lipgloss和bubbletea展示二维码（基于字符渲染）
func ShowQRCodeWithLipgloss(imageURL string, timeout time.Duration) error {
	return ShowQRCodeFromText(imageURL, timeout, 0, nil, nil, nil)
}

// ShowQRCodeWithCallback 使用 lipgloss 和 bubbletea 展示二维码，支持外部通知与交互
func ShowQRCodeWithCallback(imageURL string, timeout time.Duration, successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {
	return ShowQRCodeFromText(imageURL, timeout, 0, successChan, cancelChan, timeoutChan)
}


// imageToString 将二维码图片转换为终端高对比字符串。
//
// 关键设计：
// - 使用 ANSI 背景色输出黑/白模块，不依赖终端前景色
// - 每个模块输出两个空格，保持更接近方形的视觉比例
// - 保留明显静区（quiet zone），提高扫码器定位稳定性
// - 使用固定阈值二值化，减少灰度过渡带来的边缘模糊
// - 根据终端可用高度动态调整 scale，确保二维码尽量单屏显示
//
// 参数：
// - img: 输入二维码图片
// - maxRows: 二维码最大显示行数，<= 0 表示使用默认值
// - targetWidth: 目标终端列数（每模块 2 字符）
// - quietZoneModules: 静区模块数（建议 2，标准 4）
func imageToString(img image.Image, maxRows int, targetWidth int, quietZoneModules int) string {
	bounds := img.Bounds()
	width := bounds.Max.X - bounds.Min.X
	height := bounds.Max.Y - bounds.Min.Y

	// 目标模块宽度：在常见终端中保证足够分辨率且避免过宽换行。
	const threshold uint32 = 140
	scale := calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules, 2)

	var b strings.Builder

	// 顶部静区：输出若干行全白背景。
	for range quietZoneModules {
		for x := bounds.Min.X; x < bounds.Max.X; x += scale {
			_ = x
			b.WriteString(ansiWhite)
		}
		b.WriteString(ansiReset)
		b.WriteString("\n")
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y += scale {
		for range quietZoneModules {
			b.WriteString(ansiWhite)
		}

		for x := bounds.Min.X; x < bounds.Max.X; x += scale {
			r, g, bb, _ := img.At(x, y).RGBA()
			gray := (r + g + bb) / 3 / 257
			if gray < threshold {
				b.WriteString(ansiBlack)
			} else {
				b.WriteString(ansiWhite)
			}
		}

		for range quietZoneModules {
			b.WriteString(ansiWhite)
		}
		b.WriteString(ansiReset)
		b.WriteString("\n")
	}

	// 底部静区。
	for range quietZoneModules {
		for x := bounds.Min.X; x < bounds.Max.X; x += scale {
			_ = x
			b.WriteString(ansiWhite)
		}
		b.WriteString(ansiReset)
		b.WriteString("\n")
	}

	return b.String()
}

// imageToStringHalfBlock 将二维码图片渲染为 Unicode 半块字符字符串。
//
// 关键设计：
// - 每次处理 2 行像素，用半块字符编码上下两行（垂直密度 x2）
// - 每个模块占 1 个字符宽度（相比 ANSI 方案密度提升 2 倍）
// - 总体密度相比 ANSI 背景色块方案提升 4 倍
// - 不使用 ANSI 颜色转义序列，纯 Unicode 字符，终端兼容性极高
// - 保留静区（quiet zone），提高扫码器定位稳定性
// - 使用固定阈值二值化，减少灰度过渡带来的边缘模糊
//
// 参数：
// - img: 输入二维码图片
// - maxRows: 二维码最大显示行数，<= 0 表示使用默认值
// - targetWidth: 目标终端列数（每模块 1 字符）
// - quietZoneModules: 静区模块数（建议 2，标准 4）
func imageToStringHalfBlock(img image.Image, maxRows int, targetWidth int, quietZoneModules int) string {
	bounds := img.Bounds()
	width := bounds.Max.X - bounds.Min.X
	height := bounds.Max.Y - bounds.Min.Y

	const threshold uint32 = 140
	scale := calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules, 1)

	var b strings.Builder

	// 顶部静区：输出若干行全空格。
	for range quietZoneModules {
		for range targetWidth {
			b.WriteString(space)
		}
		b.WriteString("\n")
	}

	// 主体内容：每次处理 2 行像素，用半块字符编码上下两行。
	for y := bounds.Min.Y; y < bounds.Max.Y; y += scale * 2 {
		// 左侧静区
		for range quietZoneModules {
			b.WriteString(space)
		}

		for x := bounds.Min.X; x < bounds.Max.X; x += scale {
			// 判断上行像素是否为黑色
			r, g, bb, _ := img.At(x, y).RGBA()
			topBlack := (r+g+bb)/3/257 < threshold

			// 判断下行像素是否为黑色（如果存在）
			bottomBlack := false
			if y+scale < bounds.Max.Y {
				r2, g2, bb2, _ := img.At(x, y+scale).RGBA()
				bottomBlack = (r2+g2+bb2)/3/257 < threshold
			}

			switch {
			case topBlack && bottomBlack:
				b.WriteString(fullBlock) // 上下都黑 → 全块
			case !topBlack && !bottomBlack:
				b.WriteString(space) // 上下都白 → 空格
			case topBlack && !bottomBlack:
				b.WriteString(halfBlockUpper) // 上黑下白 → 上半块
			case !topBlack && bottomBlack:
				b.WriteString(halfBlockLower) // 上白下黑 → 下半块
			}
		}

		// 右侧静区
		for range quietZoneModules {
			b.WriteString(space)
		}
		b.WriteString("\n")
	}

	// 奇数行处理：如果总行数为奇数，最后一行单独处理。
	if height%2 == 1 {
		// 左侧静区
		for range quietZoneModules {
			b.WriteString(space)
		}

		y := bounds.Max.Y - 1
		for x := bounds.Min.X; x < bounds.Max.X; x += scale {
			r, g, bb, _ := img.At(x, y).RGBA()
			if (r+g+bb)/3/257 < threshold {
				b.WriteString(halfBlockUpper) // 黑色 → 上半块
			} else {
				b.WriteString(space) // 白色 → 空格
			}
		}

		// 右侧静区
		for range quietZoneModules {
			b.WriteString(space)
		}
		b.WriteString("\n")
	}

	return b.String()
}

// detectQRMaxRows 获取二维码可用最大行数。
//
// 设计说明：
// - 优先读取真实终端高度，扣除标题、提示文案等固定 UI 占用行
// - 设置安全下限，避免终端高度很小时二维码不可用
// - 无法获取终端大小时返回默认值，保持兼容
func detectQRMaxRows() int {
	const (
		defaultMaxRows = 24
		reservedRows   = 10
		minMaxRows     = 12
	)

	h := 0
	if _, termH, err := term.GetSize(int(os.Stdout.Fd())); err == nil {
		h = termH
	}
	if h <= 0 {
		return defaultMaxRows
	}
	maxRows := h - reservedRows
	if maxRows < minMaxRows {
		return minMaxRows
	}
	return maxRows
}

// calcQRCodeScale 计算二维码渲染步长，兼顾宽度和高度约束。
//
// 规则：
// 1. 宽度约束：按 targetWidth 先得到基础 scale
// 2. 高度约束：确保二维码行数（含上下静区）不超过 maxRows
// 3. 取两者较大值，保证不会超出目标终端高度
//
// 参数：
// - charsPerModule: 每个 QR 模块占的字符宽度（ANSI 方案=2，半块方案=1）
func calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules, charsPerModule int) int {
	if targetWidth <= 0 {
		targetWidth = 80
	}
	if charsPerModule <= 0 {
		charsPerModule = 2
	}
	targetModules := targetWidth / charsPerModule
	if targetModules < 1 {
		targetModules = 1
	}
	scaleByWidth := width / targetModules
	if scaleByWidth < 1 {
		scaleByWidth = 1
	}

	scaleByHeight := 1
	if maxRows > 0 {
		contentRows := maxRows - (quietZoneModules * 2)
		if contentRows < 1 {
			contentRows = 1
		}
		scaleByHeight = (height + contentRows - 1) / contentRows
		if scaleByHeight < 1 {
			scaleByHeight = 1
		}
	}

	if scaleByHeight > scaleByWidth {
		return scaleByHeight
	}
	return scaleByWidth
}

// resolveTargetWidth 计算二维码目标显示宽度（终端列数）。
//
// 规则：
// - userWidth > 0 时直接使用用户指定宽度（clamp 到最小 30 列）
// - userWidth == 0 时自动检测：默认宽度 = max(终端高度, 40)
//   半块字符方案下每模块 1 字符，需要足够宽度保证可扫描性
// - 无法获取终端大小时返回安全默认值 40
func resolveTargetWidth(userWidth int) int {
	if userWidth > 0 {
		return clampWidth(userWidth)
	}
	// 半块方案：默认宽度 = max(终端高度, 40)，保证 >= 40 模块（可扫描）
	_, termH, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || termH <= 0 {
		return 40 // 安全默认值
	}
	defaultWidth := max(termH, 40)
	return clampWidth(defaultWidth)
}

// clampWidth 确保宽度不低于最小值 30 列。
//
// 设计说明（D-04, D-05）：
// - 低于 30 列时静默提升到 30 列，不显示警告
// - 30 列是二维码可扫描的最低宽度阈值
func clampWidth(w int) int {
	if w < 30 {
		return 30
	}
	return w
}

// generateQRCodeString 从文本生成二维码并转换为字符串（默认配置）
func generateQRCodeString(text string) (string, error) {
	qrCode, err := qr.Encode(text, qr.M, qr.Auto)
	if err != nil {
		return "", err
	}

	return imageToString(qrCode, 0, 80, 4), nil
}

// generateQRCodeStringWithConfig 从文本生成二维码并转换为字符串（自定义宽度和静区）
func generateQRCodeStringWithConfig(text string, targetWidth int, quietZoneModules int) (string, error) {
	qrCode, err := qr.Encode(text, qr.M, qr.Auto)
	if err != nil {
		return "", err
	}
	maxRows := detectQRMaxRows()
	return imageToStringHalfBlock(qrCode, maxRows, targetWidth, quietZoneModules), nil
}

// ShowQRCodeFromText 从文本内容本地生成 QR 码并通过 Bubble Tea 展示。
//
// 设计说明（D-06, D-07, D-08）：
// - 完全本地生成，不发起 HTTP 请求
// - 支持 --width 参数控制显示宽度
// - 支持自动终端检测（width=0 时）
// - 保留与 ShowQRCodeWithCallback 相同的 channel 通信接口
// - 支持 Kitty/iTerm2 图片协议，不支持时降级到半块字符
//
// 渲染流程：
// 1. 检测终端图片协议
// 2. 如果支持 Kitty/iTerm2：
//   - 生成 QR 码图片
//   - 在 Bubble Tea 之前显示图片
//   - 启动 Bubble Tea 只处理倒计时
//
// 3. 如果不支持：
//   - 降级到半块字符渲染
//   - 启动 Bubble Tea 处理倒计时和字符渲染
//
// 参数：
// - text: QR 码内容（通常是登录 URL）
// - timeout: 二维码显示超时时间
// - width: 目标显示宽度（列数），0 表示自动检测
// - successChan: 接收登录成功通知的 channel
// - cancelChan: 发送用户取消通知的 channel
// - timeoutChan: 发送超时通知的 channel
func ShowQRCodeFromText(text string, timeout time.Duration, width int,
	successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {

	// 1. 检测终端图片协议
	protocol := detectImageProtocol()

	// 2. 根据协议选择渲染方式
	if protocol == protocolKitty || protocol == protocolIterm2 {
		return showQRCodeWithImage(text, timeout, width, protocol, successChan, cancelChan, timeoutChan)
	}

	// 3. 降级到半块字符渲染
	return showQRCodeWithHalfBlock(text, timeout, width, successChan, cancelChan, timeoutChan)
}

// resizeImage 使用最近邻插值缩放图片。
//
// 设计说明：
// - QR 码是黑白图案，最近邻插值保持边缘锐利
// - 不引入外部依赖，使用 Go 标准库 image/draw
func resizeImage(src image.Image, newW, newH int) image.Image {
	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	dst := image.NewNRGBA(image.Rect(0, 0, newW, newH))

	for y := 0; y < newH; y++ {
		for x := 0; x < newW; x++ {
			srcX := srcBounds.Min.X + x*srcW/newW
			srcY := srcBounds.Min.Y + y*srcH/newH
			dst.Set(x, y, src.At(srcX, srcY))
		}
	}

	return dst
}

// showQRCodeWithImage 使用 Kitty/iTerm2 协议显示 QR 码图片。
//
// 设计说明：
// - 从百度 API 下载 QR 码图片（text 为 QrcodeURL），保证扫码兼容性
// - 在 Bubble Tea 之前显示图片，避免与 TUI 框架冲突
// - 退出时清理终端图片
// - 下载失败时降级到半块字符渲染
func showQRCodeWithImage(text string, timeout time.Duration, width int, protocol imageProtocol,
	successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {

	// 1. 从百度 API 下载 QR 码图片
	resp, err := http.Get(text)
	if err != nil {
		// 下载失败，降级到半块字符
		return showQRCodeWithHalfBlock(text, timeout, width, successChan, cancelChan, timeoutChan)
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		// 解码失败，降级到半块字符
		return showQRCodeWithHalfBlock(text, timeout, width, successChan, cancelChan, timeoutChan)
	}

	// 2. 根据 width 参数缩放图片
	// width=0: 默认缩放到原始大小的一半
	// width>0: 缩放到 width*8 像素（每列约 8 像素）
	if width <= 0 {
		img = resizeImage(img, img.Bounds().Dx()/2, img.Bounds().Dy()/2)
	} else {
		targetPixels := width * 8
		scale := float64(targetPixels) / float64(img.Bounds().Dx())
		newH := int(float64(img.Bounds().Dy()) * scale)
		img = resizeImage(img, targetPixels, newH)
	}

	// 3. 显示图片（在 Bubble Tea 之前）
	if protocol == protocolKitty {
		if err := kittyimg.Fprintln(os.Stdout, img); err != nil {
			// Kitty 显示失败，降级到半块字符
			return showQRCodeWithHalfBlock(text, timeout, width, successChan, cancelChan, timeoutChan)
		}
	} else {
		if err := displayIterm2Image(img); err != nil {
			// iTerm2 显示失败，降级到半块字符
			return showQRCodeWithHalfBlock(text, timeout, width, successChan, cancelChan, timeoutChan)
		}
	}
	fmt.Println() // 空行分隔

	// 4. 使用 goroutine + ANSI 覆盖显示倒计时（不用 Bubble Tea，避免文字积累）
	return runCountdownWithImage(
		int(timeout/time.Second), successChan, cancelChan, timeoutChan,
	)
}

// runCountdownWithImage 在图片模式下运行倒计时。
//
// 设计说明：
// - 不使用 Bubble Tea，直接用 goroutine + ANSI \r 覆盖同一行
// - 图片已经显示在终端中，倒计时文字在图片下方固定行覆盖
// - 监听 q/Ctrl+C 输入、登录成功通知、超时
// - 抑制终端日志输出，防止日志和倒计时文字互相干扰
func runCountdownWithImage(totalSeconds int,
	successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {

	// 抑制终端日志，防止日志输出干扰倒计时光标位置
	logger.SuppressTerminal()
	defer logger.RestoreTerminal()

	// 设置原始终端模式，捕获单个按键
	var oldState *term.State
	var err error
	oldState, err = term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		// 无法设置 raw mode，降级到普通等待
		time.Sleep(time.Duration(totalSeconds) * time.Second)
		clearTerminalImages()
		if timeoutChan != nil {
			timeoutChan <- true
		}
		return nil
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// 倒计时 channel
	tick := time.NewTicker(time.Second)
	defer tick.Stop()

	// 输入监听 channel
	inputCh := make(chan byte, 1)
	go func() {
		var buf [1]byte
		for {
			if _, err := os.Stdin.Read(buf[:]); err != nil {
				return
			}
			inputCh <- buf[0]
		}
	}()

	remaining := totalSeconds
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	printCountdown := func() {
		hint := hintStyle.Render(fmt.Sprintf("请使用百度网盘APP扫描二维码登录 (倒计时: %d秒)", remaining))
		help := helpStyle.Render("按 q 或 Ctrl+C 取消")
		fmt.Printf("\r\033[K%s  %s", hint, help)
	}

	// 显示初始倒计时
	printCountdown()

	for {
		select {
		case <-tick.C:
			remaining--
			logger.Infof("二维码倒计时 %d", remaining)
			if remaining <= 0 {
				fmt.Printf("\r\033[K\n")
				clearTerminalImages()
				if timeoutChan != nil {
					timeoutChan <- true
				}
				return nil
			}
			printCountdown()

		case ch := <-inputCh:
			switch ch {
			case 'q', 3, 27: // q, Ctrl+C, Esc
				fmt.Printf("\r\033[K\n")
				clearTerminalImages()
				if cancelChan != nil {
					cancelChan <- true
				}
				return nil
			}

		case <-func() <-chan struct{} {
			if successChan == nil {
				return nil
			}
			ch := make(chan struct{})
			go func() {
				<-successChan
				close(ch)
			}()
			return ch
		}():
			// 清空倒计时行并换行，确保后续日志不与倒计时重叠
			fmt.Printf("\r\033[K\n")
			clearTerminalImages()
			return nil
		}
	}
}

// showQRCodeWithHalfBlock 使用半块字符渲染 QR 码（降级方案）。
//
// 设计说明：
// - 当终端不支持 Kitty/iTerm2 协议时使用
// - 使用 lipgloss.Place 固定布局，防止倒计时文字偏移
func showQRCodeWithHalfBlock(text string, timeout time.Duration, width int,
	successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {

	// 1. 计算实际显示宽度
	targetWidth := resolveTargetWidth(width)

	// 2. 本地生成 QR 码字符串（静区 2 模块，D-03）
	qrStr, err := generateQRCodeStringWithConfig(text, targetWidth, 2)
	if err != nil {
		return err
	}

	// 3. 启动 Bubble Tea 交互式展示
	m := qrModel{
		qrCode:    qrStr,
		remaining: int(timeout / time.Second),
		totalTime: int(timeout / time.Second),
	}

	p := tea.NewProgram(m)

	if successChan != nil {
		go func() {
			<-successChan
			p.Send(loginSuccessMsg{})
		}()
	}

	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	if fm, ok := finalModel.(qrModel); ok {
		if fm.interrupted {
			if cancelChan != nil {
				cancelChan <- true
			}
		} else if fm.timeout {
			if timeoutChan != nil {
				timeoutChan <- true
			}
		}
	}

	return nil
}

// countdownModel 是用于倒计时的 bubbletea Model（图片模式）。
//
// 设计说明：
// - 当使用 Kitty/iTerm2 协议显示图片时，Bubble Tea 只处理倒计时
// - 不渲染 QR 码（图片已在 Bubble Tea 之前显示）
// - 使用 lipgloss.Place 固定布局，防止倒计时文字偏移
type countdownModel struct {
	remaining   int
	totalTime   int
	quitting    bool
	interrupted bool
	loginDone   bool
	timeout     bool
	width       int
	height      int
}

func (m countdownModel) Init() tea.Cmd {
	return tea.Batch(tickCmd())
}

func (m countdownModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			m.interrupted = true
			return m, tea.Quit
		}

	case tickMsg:
		m.remaining--
		logger.Infof("二维码倒计时 %d", m.remaining)
		if m.remaining <= 0 {
			m.quitting = true
			m.timeout = true
			return m, tea.Quit
		}
		return m, tickCmd()

	case loginSuccessMsg:
		m.loginDone = true
		m.quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m countdownModel) View() string {
	if m.quitting {
		if m.interrupted {
			return lipgloss.NewStyle().
				Foreground(lipgloss.Color("196")).
				Render("登录已取消\n")
		}
		if m.loginDone {
			return lipgloss.NewStyle().
				Foreground(lipgloss.Color("46")).
				Bold(true).
				Render("✓ 登录成功！\n")
		}
		if m.timeout {
			return lipgloss.NewStyle().
				Foreground(lipgloss.Color("214")).
				Render("登录超时，请重试\n")
		}
		return ""
	}

	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("214")).
		Align(lipgloss.Center)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Align(lipgloss.Center)

	// 组装内容区域：倒计时提示、帮助文字
	content := lipgloss.JoinVertical(lipgloss.Center,
		hintStyle.Render(fmt.Sprintf("请使用百度网盘APP扫描二维码登录 (倒计时: %d秒)", m.remaining)),
		helpStyle.Render("按 q 或 Ctrl+C 取消"),
	)

	// 使用 lipgloss.Place 固定到终端尺寸，防止倒计时文字偏移
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			content,
		)
	}

	return content
}

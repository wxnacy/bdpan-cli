package qrcode

import (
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
	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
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

func ShowByUrl(uri string, timeout time.Duration) error {
	return ShowByUrlWithSize(uri, timeout, 100, 50)
}

// ShowByUrlWithSize 显示二维码，可以自定义显示大小
func ShowByUrlWithSize(uri string, timeout time.Duration, width, height int) error {
	var images []image.Image
	resp, err := http.Get(uri)
	if err != nil {
		return err
	}
	image, _, err := image.Decode(resp.Body)
	if err != nil {
		return err
	}
	images = append(images, image)

	if err := ui.Init(); err != nil {
		return err
	}
	defer ui.Close()

	img := widgets.NewImage(nil)
	img.SetRect(0, 0, width, height)
	index := 0
	render := func() {
		img.Image = images[index]
		img.Monochrome = true
		img.Title = "BDPan"
		ui.Render(img)
	}
	render()

	for i := range int(timeout / time.Second) {
		deadline := int(timeout/time.Second) - i
		logger.Infof("二维码倒计时 %d", deadline)
		img.Title = fmt.Sprintf("BDPan %d", deadline)
		render()
		time.Sleep(1 * time.Second)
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

// qrModel 是用于二维码展示的 bubbletea Model
//
// 设计说明：
// - 使用 bubbletea 的 Model-Update-View 架构实现响应式 UI
// - 支持实时倒计时、用户交互（q/Ctrl+C取消）、外部登录成功通知
// - 状态机设计：正常显示 -> 登录成功/用户取消/超时 -> 退出
//
// 字段说明：
// - qrCode: 二维码的字符串表示（使用背景色块渲染）
// - remaining: 剩余倒计时秒数
// - totalTime: 总倒计时时间（用于计算进度）
// - quitting: 是否正在退出（控制 View 渲染）
// - interrupted: 用户是否主动取消（按 q/Ctrl+C/Esc）
// - loginDone: 是否登录成功（外部通知）
// - timeout: 是否倒计时结束超时
type qrModel struct {
	qrCode      string
	remaining   int
	totalTime   int
	quitting    bool
	interrupted bool
	loginDone   bool
	timeout     bool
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

// View 渲染当前 UI 界面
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
		Align(lipgloss.Center).
		MarginBottom(1)

	// 不再绘制边框，避免装饰元素影响手机扫码识别
	qrStyle := lipgloss.NewStyle().
		Align(lipgloss.Center)

	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("214")).
		Align(lipgloss.Center).
		MarginTop(1)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Align(lipgloss.Center).
		MarginTop(1)

	var view strings.Builder
	view.WriteString(titleStyle.Render("BDPan 登录"))
	view.WriteString("\n\n")
	view.WriteString(qrStyle.Render(m.qrCode))
	view.WriteString("\n")
	view.WriteString(hintStyle.Render(fmt.Sprintf("请使用百度网盘APP扫描二维码登录 (倒计时: %d秒)", m.remaining)))
	view.WriteString("\n")
	view.WriteString(helpStyle.Render("按 q 或 Ctrl+C 取消"))
	view.WriteString("\n")

	return view.String()
}

// ShowQRCodeWithLipgloss 使用lipgloss和bubbletea展示二维码（基于字符渲染）
func ShowQRCodeWithLipgloss(imageURL string, timeout time.Duration) error {
	return ShowQRCodeWithCallback(imageURL, timeout, nil, nil, nil)
}

// ShowQRCodeWithCallback 使用 lipgloss 和 bubbletea 展示二维码，支持外部通知与交互
func ShowQRCodeWithCallback(imageURL string, timeout time.Duration, successChan <-chan bool, cancelChan chan<- bool, timeoutChan chan<- bool) error {
	qrStr, err := downloadAndConvertQRCode(imageURL)
	if err != nil {
		return err
	}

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

// downloadAndConvertQRCode 从 URL 下载二维码图片并转换为终端字符串
func downloadAndConvertQRCode(imageURL string) (string, error) {
	resp, err := http.Get(imageURL)
	if err != nil {
		return "", fmt.Errorf("下载二维码图片失败: %w", err)
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return "", fmt.Errorf("解码二维码图片失败: %w", err)
	}

	return imageToString(img, detectQRMaxRows()), nil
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
func imageToString(img image.Image, maxRows int) string {
	bounds := img.Bounds()
	width := bounds.Max.X - bounds.Min.X
	height := bounds.Max.Y - bounds.Min.Y

	// 目标模块宽度：在常见终端中保证足够分辨率且避免过宽换行。
	const threshold uint32 = 140
	const quietZoneModules = 4
	scale := calcQRCodeScale(width, height, 80, maxRows, quietZoneModules)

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
func calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules int) int {
	if targetWidth <= 0 {
		targetWidth = 80
	}
	scaleByWidth := width / targetWidth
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

// generateQRCodeString 从文本生成二维码并转换为字符串
func generateQRCodeString(text string) (string, error) {
	qrCode, err := qr.Encode(text, qr.M, qr.Auto)
	if err != nil {
		return "", err
	}

	return imageToString(qrCode, 0), nil
}

package terminal

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/bdpan-cli/internal/model"
	"github.com/wxnacy/bdpan-cli/pkg/bdtools"
	"github.com/wxnacy/bdpan-cli/pkg/whitetea"
	"github.com/wxnacy/go-bdpan"
)

// View 渲染整个终端界面，返回完整的视图字符串。
func (m *BDPan) View() string {
	begin := time.Now()
	logger.Debugf("BDPan View begin ===========================")
	logger.Debugf("Window size: %dx%d", m.width, m.height)

	midView := m.GetMidView()

	statusView := m.GetStatusView()

	messageView := m.GetMessageView()

	views := []string{
		midView,
	}

	views = append(
		views,
		statusView,
		messageView,
	)

	logger.Debugf("BDPan View time used %v ====================", time.Now().Sub(begin))
	view := lipgloss.JoinVertical(
		lipgloss.Top,
		views...,
	)
	return view
}

// GetFileListCursor 获取当前目录对应的文件列表光标位置。
func (m *BDPan) GetFileListCursor() int {
	i, exists := m.fileCursorMap[m.Dir]
	if exists {
		return i
	} else {
		return 0
	}
}

// GetFileListView 渲染文件列表视图。
func (m *BDPan) GetFileListView() string {
	if !m.IsLoadingFileList() && m.FileListModelIsNotNil() {
		// 尺寸改变重新加载
		// 有多选时也重新加载
		if m.changeWindowSizeState {
			m.fileListModel = m.NewFileList(m.GetCurrFiles())
			m.changeWindowSizeState = false
		}
		// 渲染之前设置光标位置
		m.fileListModel.Cursor(m.GetFileListCursor())
		return m.fileListModel.View()
	} else {
		return m.NewFileList(nil).View()
	}
}

// GetDirView 渲染当前目录路径视图。
func (m *BDPan) GetDirView() string {
	content := fmt.Sprintf("当前目录 %s", m.Dir)
	if m.Filter != "" {
		content = fmt.Sprintf("%s Filter: '%s' %d items", content, m.Filter, len(m.GetCurrFiles()))
	}
	return baseStyle.Width(m.GetMidWidth() - 2).Render(content)
}

// GetCenterView 渲染中间面板（目录路径 + 文件列表）。
func (m *BDPan) GetCenterView() string {
	return lipgloss.JoinVertical(
		lipgloss.Top,
		m.GetDirView(),
		m.GetFileListView(),
	)
}

// GetRightView 渲染右侧面板（文件详情 + 输入框 + 确认框 + 帮助）。
func (m *BDPan) GetRightView() string {
	if m.fileContentModel != nil {
		return m.fileContentModel.View()
	}
	fileinfoView := m.GetFileInfoView(nil)
	if m.FileListModelIsNotNil() && m.FilesIsNotNil() {
		f, err := m.fileListModel.GetSelectFile()
		if err != nil {
			// tea.Quit()
			return ""
		}
		fileinfoView = m.GetFileInfoView(f)
	}

	rightViews := []string{
		fileinfoView,
	}
	logger.Debugf("input focused %v", m.InputFocused())
	if m.InputFocused() {
		logger.Debugf("input")
		rightViews = append(rightViews, m.GetInputView())
	}
	if m.ConfirmFocused() {
		rightViews = append(rightViews, m.GetConfirmView())
	}
	rightViews = append(rightViews, m.GetHelpView())

	return lipgloss.JoinVertical(
		lipgloss.Top,
		rightViews...,
	)
}

// GetMidView 渲染主内容区域（左侧快速访问 + 中间文件列表 + 右侧详情）。
func (m *BDPan) GetMidView() string {
	// quick
	leftView := m.quickModel.View()

	// filelist
	centerView := m.GetCenterView()

	// right
	// fileinfo
	rightView := m.GetRightView()

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftView,
		centerView,
		rightView,
	)
}

// GetHelpView 渲染帮助信息视图（焦点帮助 + 全局帮助）。
func (m *BDPan) GetHelpView() string {
	var keymap help.KeyMap
	switch {
	case m.fileListModel.Focused():
		if m.FileListModelIsNotNil() {
			keymap = m.fileListModel.KeyMap
		}
	case m.quickModel.Focused():
		keymap = m.quickModel.KeyMap
	}
	style := baseStyle.Padding(0, 1)
	// 焦点帮助
	var focusedView string
	if keymap != nil {
		focusedView = style.Render(m.helpModel.View(keymap))
	}
	// 全局帮助
	view := style.Render(m.helpModel.View(m.KeyMap))
	// 拼接全局帮助信息
	return focusedView + "\n" + view
}

// GetMessageView 渲染底部消息栏。
func (m *BDPan) GetMessageView() string {
	commonStyle := lipgloss.
		NewStyle().
		Width(m.GetWidth())
		// Width(m.GetWidth() / 2)
	// confirmView := commonStyle.
	// Align(lipgloss.Left).
	// Render("确认")
	messageView := commonStyle.
		Align(lipgloss.Left).
		Render(m.message)
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		// confirmView,
		messageView,
	)
}

// GetStatusView 渲染底部状态栏（容量、用户信息、当前文件路径）。
func (m *BDPan) GetStatusView() string {
	w := lipgloss.Width
	statusNugget := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFDF5")).
		Padding(0, 1)

	statusBarStyle := lipgloss.NewStyle().
		Foreground(lipgloss.AdaptiveColor{Light: "#343433", Dark: "#C1C6B2"}).
		Background(lipgloss.AdaptiveColor{Light: "#D9DCCF", Dark: "#353533"})

	encodingStyle := statusNugget.
		Background(lipgloss.Color("#A550DF")).
		Align(lipgloss.Right)

	statusText := lipgloss.NewStyle().Inherit(statusBarStyle)

	fishCakeStyle := statusNugget.Background(lipgloss.Color("#6124DF"))

	usedText := "-/-"
	capacityStyle := lipgloss.NewStyle().
		Inherit(statusBarStyle).
		Foreground(lipgloss.Color("#FFFDF5")).
		Padding(0, 1).
		MarginRight(1)
	// Set a default background color
	capacityStyle = capacityStyle.Background(lipgloss.Color("#874BFD"))

	if m.pan != nil {
		usedText = fmt.Sprintf("%s/%s", m.pan.GetUsedStr(), m.pan.GetTotalStr())

		p := float64(0)
		if m.pan.Total > 0 {
			p = float64(m.pan.Used) / float64(m.pan.Total)
		}
		if p < 0 {
			p = 0
		}
		if p > 1 {
			p = 1
		}

		// Progress bar
		barWidth := 10
		filledWidth := int(p * float64(barWidth))
		bar := strings.Repeat("■", filledWidth) + strings.Repeat("□", barWidth-filledWidth)
		usedText = fmt.Sprintf("%s %s", usedText, bar)

		// Gradient from Green to Red
		r := int(255 * p)
		g := int(255 * (1 - p))
		b := 0
		bgColor := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
		capacityStyle = capacityStyle.Background(bgColor)
	}
	// 展示容量
	capacity := capacityStyle.Render(fmt.Sprintf(
		"容量 %s",
		usedText,
	))

	// right
	encoding := ""
	fishCake := ""
	if !m.UserIsNil() {
		encoding = encodingStyle.Render(m.user.GetNetdiskName())
		fishCake = fishCakeStyle.Render(m.user.GetVipName())
	}

	// mid
	fileLineText := ""
	if m.FileListModelIsNotNil() && m.FilesIsNotNil() {
		f, err := m.fileListModel.GetSelectFile()
		if err != nil {
			tea.Quit()
			return ""
		}
		fileLineText = fmt.Sprintf("%s", f.Path)
	}
	statusVal := statusText.
		Width(m.GetWidth() - w(capacity) - w(encoding) - w(fishCake)).
		Render(fileLineText)

	return lipgloss.JoinHorizontal(lipgloss.Top,
		capacity,
		statusVal,
		encoding,
		fishCake,
	)
}

// GetFileInfoView 渲染文件详情视图。
func (m *BDPan) GetFileInfoView(f *model.File) string {
	// leftW := 10
	// 2 是边框的长度
	// rightW := m.GetRightWidth() - leftW - 2

	var fileInfo *bdpan.FileInfo
	if f != nil {
		fileInfo = f.FileInfo
	}
	width := m.GetRightWidth()
	height := m.GetMidHeight() - 4
	// 减去输入框的高度
	if m.InputFocused() {
		height -= lipgloss.Height(m.inputModel.View())
	}
	// 减去帮助信息的高度
	height -= lipgloss.Height(m.GetHelpView())
	// 需要确认框时减去确认框的高度
	if m.ConfirmFocused() {
		height -= lipgloss.Height(m.GetConfirmView())
	}

	views, _ := bdtools.GetFileInfoView(
		fileInfo,
		whitetea.Width(width),
		whitetea.Height(height),
	)

	return baseStyle.Render(views) + "\n"
}

// GetRightExtModels 返回右侧面板中激活的扩展模型列表。
func (m *BDPan) GetRightExtModels() []whitetea.Model {
	models := make([]whitetea.Model, 0)
	if m.InputFocused() {
		models = append(models, m.inputModel)
	}
	if m.ConfirmFocused() {
		models = append(models, m.confirmModel)
	}
	return models
}

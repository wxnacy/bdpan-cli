package terminal

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/bdpan-cli/internal/model"
	wtea "github.com/wxnacy/bdpan-cli/pkg/whitetea"
)

func (m *BDPan) InputFocused() bool {
	return m.inputModel != nil && m.inputModel.Focused()
}

func (m *BDPan) InputBlur() {
	m.inputModel = nil
}

func (m *BDPan) GetInputView() string {
	m.inputModel.SetWidth(m.GetRightWidth())
	return m.inputModel.View()
}

func (m *BDPan) ConfirmFocused() bool {
	return m.confirmModel != nil && m.confirmModel.Focused()
}

func (m *BDPan) GetConfirmView() string {
	return m.confirmModel.View()
}

func (m *BDPan) FileListFocus() *BDPan {
	m.fileListModel.Focus()
	m.quickModel.Blur()
	if m.confirmModel != nil {
		m.confirmModel.Blur()
	}
	return m
}

// 改变显示的目录
func (m *BDPan) Goto(dir string) tea.Cmd {
	if m.IsLoadingFileList() {
		return m.SendLoadingMessage()
	}

	m.Dir = dir
	files := m.GetFiles(m.Dir)
	if files == nil {
		// 没有缓存时打开 Loading
		m.EnableLoadingFileList()
		return m.SendGoto(dir)
	} else {
		// 快速切换
		m.SetFilesAndFocus(files)
	}
	return nil
}

// 设置消息
func (m *BDPan) SetMessage(msg string, args ...any) {
	if len(args) == 0 {
		m.message = msg
	} else {
		m.message = fmt.Sprintf(msg, args...)
	}
	logger.Infoln(m.message)
}

func (m *BDPan) SetSomeTaskMessage() {
	m.SetMessage("相同任务已添加")
}

func (m *BDPan) MessageIsNotNil() bool {
	return m.message != ""
}

func (m *BDPan) SendLoadingMessage() tea.Cmd {
	return m.SendMessage("数据加载中，稍后再试...")
}

func (m *BDPan) SendClipboardMessage(msg string) tea.Cmd {
	return m.SendMessage("'%s' 复制到剪切板中", msg)
}

func (m *BDPan) SendMessage(msg string, a ...any) tea.Cmd {
	s := msg
	if len(a) > 0 {
		s = fmt.Sprintf(msg, a...)
	}
	m.message = s
	if m.messageTimer != nil {
		m.messageTimer.Stop()
	}
	m.messageTimer = time.NewTimer(m.messageLifetime)
	return func() tea.Msg {
		<-m.messageTimer.C
		return MessageTimeoutMsg{}
	}
}

func (m *BDPan) SendRunTask(t *Task) tea.Cmd {
	t.Status = StatusRunning
	return tea.Batch(
		func() tea.Msg {
			return RunTaskMsg{
				Task: t,
			}
		},
		m.SendMessage("%s", t.String()),
	)
}

func (m *BDPan) SendMsg(msg tea.Msg) tea.Cmd {
	return func() tea.Msg {
		return msg
	}
}

// 发送显示确认框消息
//
// 参数:
//   - title: 展示标题
//   - data: 确认框携带的额外信息
//   - fromModel: 从哪个模型跳转的，方便返回聚焦
func (m *BDPan) SendShowConfirm(
	title string,
	data wtea.ExtData,
	fromModel wtea.Model,
) tea.Cmd {
	m.fileListModel.Blur()
	m.quickModel.Blur()
	return func() tea.Msg {
		return ShowConfirmMsg{
			Title: title,
			Data:  data,
			Model: fromModel,
		}
	}
}

// 发送显示输入框消息
//
// 参数:
//   - title: 展示标题
//   - text: 展示文本
//   - task: 任务
//   - fromModel: 从哪个模型跳转的，方便返回聚焦
func (m *BDPan) SendShowInput(
	title, text string,
	task *Task,
	fromModel wtea.Model,
) tea.Cmd {
	fromModel.Blur()
	m.inputTask = task
	return func() tea.Msg {
		return ShowInputMsg{
			Title: title,
			Text:  text,
			Model: fromModel,
		}
	}
}

// 发送跳转目录的命令
// 实时获取最新结果
func (m *BDPan) SendGoto(dir string) tea.Cmd {
	m.EnableLoadingFileList()
	return func() tea.Msg {
		return GotoMsg{
			Dir: dir,
		}
	}
}

func (m *BDPan) SendDeleteQuick(q *model.Quick) tea.Cmd {
	return func() tea.Msg {
		return DeleteQuickMsg{Quick: q}
	}
}

func (m *BDPan) SendRefreshQuick() tea.Cmd {
	return func() tea.Msg {
		return RefreshQuickMsg{}
	}
}

func (m *BDPan) SendRefreshPan() tea.Cmd {
	return func() tea.Msg {
		return RefreshPanMsg{}
	}
}

func (m *BDPan) SendRefreshUser() tea.Cmd {
	return func() tea.Msg {
		return RefreshUserMsg{}
	}
}

func (m *BDPan) SetLastKey(msg tea.KeyMsg) *BDPan {
	m.lastKey = &msg
	return m
}

func (m *BDPan) ClearLastKey() *BDPan {
	m.lastKey = nil
	return m
}

func (m *BDPan) MatcheKeys(msg tea.KeyMsg, b ...key.Binding) bool {
	curKey := msg.String()
	lastKey := ""
	if m.lastKey != nil {
		lastKey = m.lastKey.String()
	}
	combKey := lastKey + curKey
	for _, binding := range b {
		for _, k := range binding.Keys() {
			if binding.Enabled() {
				if combKey == k {
					return true
				}
				if curKey == k {
					return true
				}
			}
		}
	}
	return false
}

package terminal

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/bdpan-cli/internal/model"
	wtea "github.com/wxnacy/bdpan-cli/pkg/whitetea"
	bdpan "github.com/wxnacy/go-bdpan"
)

// Init 初始化 BDPan 模型，返回启动时需要执行的命令批次。
func (m *BDPan) Init() tea.Cmd {
	begin := time.Now()
	logger.Debugf("BDPan Init begin ============================")

	m.SetFiles(m.files)
	m.SetQuicks(m.quicks)

	m.confirmModel = wtea.NewConfirm("", baseFocusStyle)

	logger.Debugf("BDPan Init time used %v ====================", time.Since(begin))
	cmds := []tea.Cmd{
		m.SendRefreshQuick(),
		m.SendGoto(m.Dir),
		m.SendRefreshPan(),
		m.SendRefreshUser(),
	}

	// 初始化展示消息
	if m.message != "" {
		cmds = append(cmds, m.SendMessage("%s", m.message))
	}

	return tea.Batch(cmds...)
}

// Update 处理所有消息并返回更新后的模型和命令。
func (m *BDPan) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	begin := time.Now()
	logger.Debugf("BDPan Update begin ===========================")
	var cmds []tea.Cmd
	var cmd tea.Cmd
	// var err error
	logger.Infof("Update by msg: -%v-", msg)

	flag, cmd := m.ListenCombKeyMsg(msg)
	cmds = append(cmds, cmd)
	if flag {
		// 监听到组合键位后的操作
		// 清理上一个key
		m.ClearLastKey()
	} else {
		// m.SetLastKey(msg)
		var isKeyMsg bool
		isKeyMsg, cmd = m.ListenKeyMsg(msg)
		if isKeyMsg {
			// 监听不到组合键位才设置最后一个键位
			m.SetLastKey(msg.(tea.KeyMsg))
		} else {
			_, cmd = m.ListenOtherMsg(msg)
		}
	}

	logger.Infof("记录最后的键位是 %v", m.lastKey)
	logger.Debugf("BDPan Update time used %v ==================", time.Since(begin))
	return m, cmd
}

// ListenRunTaskMsg 处理任务执行消息，根据任务类型执行对应操作。
func (m *BDPan) ListenRunTaskMsg(msg RunTaskMsg) (bool, tea.Cmd) {
	var cmds []tea.Cmd
	var err error
	// 运行任务
	t := msg.Task

	switch t.Binding {
	case m.quickModel.TaskMap.Edit:
		// 修改快速访问
		q := t.Data.(*model.Quick)
		q.Key = t.Ext.(string)
		if _, err := model.Save(q); err != nil {
			logger.Errorf("保存快速访问失败: %v", err)
		}
	// 文件列表任务
	case m.fileListModel.TaskMap.AddQuick:
		// 添加快速访问
		f := t.Data.(*model.File)
		q := f.ToQuick()
		q.Key = t.Ext.(string)
		if _, err := model.Save(q); err != nil {
			logger.Errorf("保存快速访问失败: %v", err)
		}
		cmds = append(cmds, m.SendRefreshQuick(), m.SendMessage("%s 已添加快速访问，快速访问键位: g%s", f.Path, q.Key))
	case m.fileListModel.TaskMap.ShowContent:
		// 预览文件
		f := t.Data.(*bdpan.FileInfo)
		return m.PreviewFile(f)
	case m.fileListModel.TaskMap.Filter:
		// 过滤
		m.Filter = t.Ext.(string)
		m.fileListModel = m.NewFileList(m.GetCurrFiles())
	default:
		switch t.Type {
		case TypeRename:
			_, err = m.fileHandler.RenameFile(t.File.Path, t.Ext.(string))
			if err == nil {
				// 删除成功后刷新目录
				cmds = append(cmds, m.SendGoto(m.Dir))
			}
		case TypeDelete:
			var paths []string
			if m.HasSelectFile() {
				// 有选中文件时使用集合删除
				paths = m.GetSelectFilePaths()
				m.ClearSelectFileMap()
			} else {
				paths = append(paths, t.File.Path)
			}

			_, err = m.fileHandler.DeleteFiles(paths...)
			if err == nil {
				// 删除成功后刷新目录
				cmds = append(cmds, m.SendGoto(m.Dir))
			}
		case TypePaste:
			// 移动文件
			cutPaths := m.GetCutSelectFilePaths()
			if len(cutPaths) > 0 {
				moveDir := t.Dir
				logger.Debugf("%v Move to %s", cutPaths, moveDir)
				_, err = m.fileHandler.MoveFiles(moveDir, cutPaths...)
				m.ClearCutSelectFileMap()
				if err == nil {
					// 黏贴成功后刷新目录
					cmds = append(
						cmds,
						m.SendGoto(m.Dir),
						m.SendMessage("黏贴成功 %s", strings.Join(cutPaths, " ")),
					)
				}
			}
		case TypeDownload:
			req := dto.NewDownloadReq()
			req.Path = t.File.Path
			err = m.fileHandler.CmdDownload(req)
		}
	}
	// 将 m.DoneTask(t, err) 放到 cmds 中第一个
	cmds = append([]tea.Cmd{m.DoneTask(t, err)}, cmds...)
	return true, tea.Batch(cmds...)
}

// ListenOtherMsg 处理非键盘消息（窗口尺寸、目录跳转、确认框等）。
func (m *BDPan) ListenOtherMsg(msg tea.Msg) (bool, tea.Cmd) {
	var flag bool = true
	var cmds []tea.Cmd
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// 更改尺寸后,重新获取模型
		// m.ChangeDir(m.Dir)
		m.changeWindowSizeState = true
		// 修改quick size
		m.quickModel.
			Width(m.GetLeftWidth()).
			Height(m.GetMidHeight())
		m.quickModel, cmd = m.quickModel.Update(msg)
		cmds = append(cmds, cmd)
	case GotoMsg:
		// 跳转指定目录，一般指使用远程获取
		// 新获取文件列表
		files, err := m.fileHandler.GetFilesAndSave(msg.Dir, 1)
		if err != nil {
			return false, tea.Quit
		}
		m.Dir = msg.Dir
		m.SetFilesAndFocus(files)
	case ShowConfirmMsg:
		// 展示确认框
		m.confirmModel.
			Title(msg.Title).
			Width(m.GetRightWidth()).
			Value(false).
			Data(msg.Data).
			FromModel(msg.Model).
			Focus()
	case ShowInputMsg:
		// 展示输入框
		m.inputModel = NewInput(msg.Title, msg.Text)
		m.inputModel.SetFromModel(msg.Model)
	case DeleteQuickMsg:
		// 删除快捷方式
		if _, err := model.DeleteById[model.Quick](int(msg.Quick.ID)); err != nil {
			logger.Errorf("删除快速访问失败: %v", err)
		}
		cmds = append(cmds, m.SendRefreshQuick(), m.SendMessage("删除快速访问 %s", msg.Quick.Path))
	case RunTaskMsg:
		return m.ListenRunTaskMsg(msg)
	case ChangeFilesMsg:
		// 异步加载文件列表
		// TODO: 可以删除的地方
		m.SetFiles(msg.Files)
	case RefreshPanMsg:
		// 刷新网盘信息
		pan, err := m.authHandler.GetPan()
		if err != nil {
			return flag, tea.Quit
		}
		m.pan = pan
	case RefreshUserMsg:
		// 刷新用户信息
		user, err := m.authHandler.GetUser()
		if err != nil {
			return flag, tea.Quit
		}
		m.user = user
	case RefreshQuickMsg:
		// 刷新快速访问
		quicks, err := model.FindItems[model.Quick]()
		if err != nil {
			logger.Errorf("获取快速访问列表失败: %v", err)
		}
		m.SetQuicks(quicks)
	case ChangePanMsg:
		// 异步加载 pan 信息
		m.pan = msg.Pan
	case ChangeUserMsg:
		// 异步加载 user 信息
		m.user = msg.User
	case MessageTimeoutMsg:
		// 消息过期
		m.message = ""
		if m.messageTimer != nil {
			m.messageTimer.Stop()
		}

	}
	return flag, tea.Batch(cmds...)
}

// ListenKeyMsg 处理单键消息，返回是否消费了该消息。
func (m *BDPan) ListenKeyMsg(msg tea.Msg) (bool, tea.Cmd) {
	flag := true
	var cmds []tea.Cmd
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.KeyMap.Exit):
			// 退出程序
			return true, tea.Quit
		case key.Matches(msg, m.KeyMap.Esc):
			// 退出当前状态
			m.Filter = ""
			m.ClearSelectFileMap()
			m.ClearCutSelectFileMap()
			m.fileListModel = m.NewFileList(m.GetCurrFiles())
			m.FileListFocus()
			if m.InputFocused() {
				m.InputBlur()
				// m.FileListFocus()
			}
			if m.ConfirmFocused() {
				m.confirmModel.Blur()
				// m.FileListFocus()
			}
			if m.FileContentFocused() {
				m.fileContentModel = nil
			}
		case key.Matches(msg, m.KeyMap.Help):
			// 退出程序
			m.helpModel.ShowAll = !m.helpModel.ShowAll
		// case key.Matches(msg, m.KeyMap.MovePaneLeft):
		// // 向左移动面板
		// if m.fileListModel.Focused() {
		// m.quickModel.Focus()
		// m.fileListModel.Blur()
		// }
		case key.Matches(msg, m.KeyMap.MovePaneRight):
			// 向右移动面板
			if m.quickModel.Focused() {
				m.FileListFocus()
			}
		case key.Matches(msg, m.KeyMap.Restore):
			// 重置工作区
			m.NextAction = "restore"
			return true, tea.Quit
		case key.Matches(msg, m.KeyMap.Refresh):
			// 刷新目录
			// 盘信息
			cmds = append(cmds, m.SendGoto(m.Dir), m.SendRefreshPan())
		case m.fileListModel.Focused():
			return m.ListenFileListKeyMsg(msg)
		case m.ConfirmFocused():
			// 光标聚焦在确认框中
			if m.confirmModel != nil {
				m.confirmModel, cmd = m.confirmModel.Update(msg)
				cmds = append(cmds, cmd)
				if !m.confirmModel.Focused() {
					fromModel := m.confirmModel.GetFromModel()
					if fromModel != nil {
						fromModel.Focus()
					}
				}

				// 执行任务
				if m.confirmModel.GetValue() {
					switch d := m.confirmModel.GetData().(type) {
					case *Task:
						cmds = append(cmds, m.SendRunTask(d))
					case tea.Cmd:
						cmds = append(cmds, d)
					}
				}
			}
		case m.InputFocused():
			// 监听输入框
			_, cmd := m.inputModel.Update(msg)
			cmds = append(cmds, cmd)

			switch {
			case key.Matches(msg, m.inputModel.KeyMap.Enter):
				fromM := m.inputModel.GetFromModel()
				fromM.Focus()
				m.inputTask.Ext = m.inputModel.Value()
				cmds = append(cmds, m.SendRunTask(m.inputTask))
				m.inputModel = nil
			}
		case m.FileContentFocused():
			// 监听文件内容
			newM, cmd := m.fileContentModel.Update(msg)
			m.fileContentModel = newM.(*FileContent)
			cmds = append(cmds, cmd)

			switch {
			case key.Matches(msg, m.fileContentModel.KeyMap.Esc):
				m.FileListFocus()
				m.fileContentModel = nil
			}
		case m.quickModel.Focused():
			// 聚焦在快速访问
			m.quickModel, cmd = m.quickModel.Update(msg)
			switch {
			case key.Matches(msg, m.quickModel.GetKeyMap().Enter):
				// 跳转
				m.FileListFocus()
				q := m.quickModel.GetSelect()
				cmds = append(cmds, m.SendGoto(q.Path))
			case key.Matches(msg, m.quickModel.GetKeyMap().Edit):
				// 修改
				q := m.quickModel.GetSelect()
				task := m.AddTask(m.quickModel.TaskMap.Edit)
				task.Data = q
				logger.Debugf("EditQuick %v", task)
				cmds = append(cmds, m.SendShowInput(
					"请输入快速访问 Key", q.Key,
					task,
					m.quickModel,
				))
			case key.Matches(msg, m.quickModel.GetKeyMap().Delete):
				q := m.quickModel.GetSelect()
				cmd = m.SendShowConfirm(
					fmt.Sprintf("确认删除快速访问 %s?", q.Path),
					m.SendDeleteQuick(q),
					m.quickModel,
				)
				cmds = append(cmds, cmd)
			}
		}
	default:
		flag = false
	}
	return flag, tea.Batch(cmds...)
}

// ListenCombKeyMsg 监听两个键位的组合
func (m *BDPan) ListenCombKeyMsg(msg tea.Msg) (bool, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd
	flag := true
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if !m.MatcheKeys(msg, m.KeyMap.GetCombKeys(m.GetQuickKeys())...) {
			return false, cmd
		}
		switch {
		case m.MatcheKeys(msg, m.KeyMap.GetCopyKeys()...):
			// 监听复制键位
			var copyText string
			switch {
			case m.MatcheKeys(msg, m.KeyMap.CopyPath):
				logger.Infoln(m.KeyMap.CopyPath.Help().Desc)
				selectFile, err := m.GetSelectFile()
				if !m.IsLoadingFileList() && err == nil {
					copyText = selectFile.Path
				}
			case m.MatcheKeys(msg, m.KeyMap.CopyDir):
				logger.Infoln(m.KeyMap.CopyDir.Help().Desc)
				copyText = m.Dir
			case m.MatcheKeys(msg, m.KeyMap.CopyFSID):
				logger.Infoln(m.KeyMap.CopyFSID.Help().Desc)
				selectFile, err := m.GetSelectFile()
				if !m.IsLoadingFileList() && err == nil {
					copyText = strconv.Itoa(int(selectFile.FSID))
				}
			case m.MatcheKeys(msg, m.KeyMap.CopyFilename):
				logger.Infoln(m.KeyMap.CopyFilename.Help().Desc)
				selectFile, err := m.GetSelectFile()
				if !m.IsLoadingFileList() && err == nil {
					copyText = selectFile.GetFilename()
				}
			case m.MatcheKeys(msg, m.KeyMap.CopyFilenameWithoutExt):
				logger.Infoln(m.KeyMap.CopyFilenameWithoutExt.Help().Desc)
				selectFile, err := m.GetSelectFile()
				if !m.IsLoadingFileList() && err == nil {
					filename := selectFile.GetFilename()
					// 获取文件名（包含扩展名）
					baseName := filepath.Base(filename)
					// 获取扩展名
					ext := filepath.Ext(filename)
					// 获取文件名（不包含扩展名）
					copyText = baseName[:len(baseName)-len(ext)]
				}
			}
			if copyText != "" {
				clipboard.WriteAll(copyText)
				cmds = append(cmds, m.SendClipboardMessage(copyText))
			}
			if m.IsLoadingFileList() {
				cmds = append(cmds, m.SendLoadingMessage())
			}
		case m.MatcheKeys(msg, m.KeyMap.GetGotoKeys(m.GetQuickKeys())...):
			// 监听 Goto 键位
			var gotoDir string
			switch {
			case m.MatcheKeys(msg, m.KeyMap.GotoRoot):
				gotoDir = "/"
			default:
				q := m.GetQuickByKeyStr(msg.String())
				if q != nil {
					gotoDir = q.Path
				}
			}
			if gotoDir != "" {
				cmds = append(
					cmds,
					m.Goto(gotoDir),
					m.SendMessage("快速跳转 %s", gotoDir),
				)
			}
		}
	default:
		flag = false
	}
	return flag, tea.Batch(cmds...)
}

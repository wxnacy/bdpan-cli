package terminal

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/wxnacy/bdpan-cli/internal/handler"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/bdpan-cli/internal/model"
	wtea "github.com/wxnacy/bdpan-cli/pkg/whitetea"
)

// ==================== 消息类型定义 ====================

type RunTaskMsg struct {
	Task *Task
}

type ShowConfirmMsg struct {
	Title string
	Data  wtea.ExtData
	Model wtea.Model
}

type ShowInputMsg struct {
	Title string
	Text  string
	Model wtea.Model
}

type GotoMsg struct {
	Dir string
}

type (
	RefreshPanMsg   struct{}
	RefreshUserMsg  struct{}
	RefreshQuickMsg struct{}
	DeleteQuickMsg  struct {
		Quick *model.Quick
	}
)

type ChangeFilesMsg struct {
	Files []*model.File
}
type ChangePanMsg struct {
	Pan *model.Pan
}
type ChangeUserMsg struct {
	User *model.User
}

type MessageTimeoutMsg struct{}

// ==================== 构造函数 ====================

func NewBDPan(dir string) (*BDPan, error) {
	begin := time.Now()
	quicks := []*model.Quick{
		{
			Filename: "我的应用数据",
			Path:     "/apps",
			Key:      "1",
		},
	}

	item := &BDPan{
		Dir:              dir,
		files:            make([]*model.File, 0),
		filesMap:         make(map[string][]*model.File, 0),
		fileCursorMap:    make(map[string]int, 0),
		taskMap:          make(map[int]*Task, 0),
		selectFileMap:    make(map[string]*model.File, 0),
		cutSelectFileMap: make(map[string]*model.File, 0),
		quicks:           quicks,
		messageLifetime:  time.Second,
		fileHandler:      handler.GetFileHandler(),
		authHandler:      handler.GetAuthHandler(),
		KeyMap:           DefaultKeyMap(),
		helpModel:        help.New(),
	}
	logger.Debugf("NewDBPan time used %v", time.Since(begin))
	return item, nil
}

// ==================== BDPan 结构体 ====================

// RestoreState 从旧实例恢复状态（窗口重建时使用）。
func (m *BDPan) RestoreState(old *BDPan) {
	if old == nil {
		return
	}
	m.Dir = old.Dir
	m.fileCursorMap = old.fileCursorMap
	// m.selectFileMap = old.selectFileMap
	// m.cutSelectFileMap = old.cutSelectFileMap
	m.message = old.message // Carry over the message from the previous run
}

type BDPan struct {
	Dir string

	// 需要离开 bubbles 执行的任务通知
	NextAction    string
	ActionPayload any

	// Data
	taskMap          map[int]*Task
	pan              *model.Pan
	user             *model.User
	selectFileMap    map[string]*model.File // 选中的文件集合
	cutSelectFileMap map[string]*model.File // 剪切选中的文件集合
	Filter           string                 // 过滤信息

	// message
	message         string
	messageTimer    *time.Timer
	messageLifetime time.Duration // 消息生命周期

	// help
	helpModel help.Model

	// input
	inputModel *Input
	inputTask  *Task

	// state
	// 改变窗口尺寸
	changeWindowSizeState bool

	KeyMap  KeyMap
	lastKey *tea.KeyMsg

	fileHandler *handler.FileHandler
	authHandler *handler.AuthHandler

	// Terminal
	width  int
	height int

	// filelist
	files             []*model.File
	filesMap          map[string][]*model.File // 文件列表缓存
	fileCursorMap     map[string]int           // 文件光标选择记录
	fileListModel     *FileList
	fileListViewState bool

	// fileContent
	fileContentModel *FileContent

	// quick
	quicks     []*model.Quick
	quickKeys  []key.Binding
	quickModel *Quick

	// confirm
	confirmModel *wtea.Confirm
}

// ==================== 窗口尺寸 ====================

func (m *BDPan) GetWidth() int {
	w := 100
	if m.width > 0 {
		w = m.width
	}
	// logger.Debugf("View Window Width %d", w)
	return w
}

func (m *BDPan) GetHeight() int {
	h := 20
	if m.height > 0 {
		h = m.height
	}
	// logger.Debugf("View Window Height %d", h)
	return h
}

// ==================== 文件选择相关 ====================

// 获取选中文件的地址列表
func (m *BDPan) GetSelectFilePaths() []string {
	var paths []string
	for path := range m.selectFileMap {
		paths = append(paths, path)
	}
	return paths
}

// 清空选中文件集合
func (m *BDPan) ClearSelectFileMap() {
	m.selectFileMap = make(map[string]*model.File, 0)
}

// 是否有选中的文件
func (m *BDPan) HasSelectFile() bool {
	return len(m.selectFileMap) > 0
}

func (m *BDPan) GetSelectFiles() []*model.File {
	files := make([]*model.File, 0)
	for _, file := range m.selectFileMap {
		files = append(files, file)
	}
	return files
}

func (m *BDPan) GetSelectFile() (*model.File, error) {
	if m.FileListModelIsNotNil() {
		return m.fileListModel.GetSelectFile()
	}
	return nil, fmt.Errorf("not found select file")
}

// 获取剪切选中文件的地址列表
func (m *BDPan) GetCutSelectFilePaths() []string {
	var paths []string
	for path := range m.cutSelectFileMap {
		paths = append(paths, path)
	}
	return paths
}

func (m *BDPan) GetCutSelectFiles() []*model.File {
	var files []*model.File
	for _, f := range m.cutSelectFileMap {
		files = append(files, f)
	}
	return files
}

// 清空剪切选中文件集合
func (m *BDPan) ClearCutSelectFileMap() {
	m.cutSelectFileMap = make(map[string]*model.File, 0)
}

// ==================== 文件列表相关 ====================

func (m *BDPan) GetFiles(dir string) []*model.File {
	files, _ := m.filesMap[dir]
	return files
}

func (m *BDPan) GetCurrFiles() []*model.File {
	files := m.files
	if m.Filter != "" {
		newFiles := make([]*model.File, 0)
		for _, file := range files {
			if strings.Contains(file.GetFilename(), m.Filter) {
				newFiles = append(newFiles, file)
			}
		}
		return newFiles
	}
	return files
}

func (m *BDPan) SetFiles(files []*model.File) *BDPan {
	m.files = files
	m.filesMap[m.Dir] = files
	m.fileListModel = m.NewFileList(m.GetCurrFiles())
	m.DisableLoadingFileList()
	m.RefreshQuickSelect()
	// TODO: 已经在 fileListModel 渲染之前设置光标，理论上可以删除这里的设置
	// 设置光标位置
	m.fileListModel.Cursor(m.GetFileListCursor())
	return m
}

func (m *BDPan) SetFilesAndFocus(files []*model.File) *BDPan {
	m.SetFiles(files)
	m.FileListFocus()
	return m
}

// ==================== Quick 相关 ====================

func (m *BDPan) GetQuickKeys() []key.Binding {
	// logger.Debugf("GetQuickKeys %v", m.quickKeys)
	return m.quickKeys
}

func (m *BDPan) GetQuickByKeyStr(k string) *model.Quick {
	for _, v := range m.quicks {
		if k == v.Key {
			return v
		}
	}
	return nil
}

func (m *BDPan) GetQuickByPath(p string) *model.Quick {
	for _, v := range m.quicks {
		if p == v.Path {
			return v
		}
	}
	return nil
}

func (m *BDPan) SetQuicks(q []*model.Quick) {
	if q != nil && len(q) > 0 {
		m.quicks = q
	}
	keys := make([]key.Binding, 0)
	for _, quick := range q {
		if quick.Key != "" {
			k := "g" + quick.Key
			keys = append(keys, key.NewBinding(
				key.WithKeys(k),
				key.WithHelp(k, fmt.Sprintf("Go to the %s", quick.Path)),
			))
		}
	}
	m.quickKeys = keys

	var focused bool
	if m.quickModel != nil {
		focused = m.quickModel.Focused()
	}
	m.quickModel = NewQuick("快速访问", m.quicks, baseStyle).
		Width(m.GetLeftWidth()).
		Height(m.GetMidHeight())
	if focused {
		m.quickModel.Focus()
	}
}

func (m *BDPan) RefreshQuickSelect() *BDPan {
	// 定位快速访问
	for i, v := range m.quicks {
		if v.Path == m.Dir {
			m.quickModel.Select(i)
		}
	}
	return m
}

// ==================== 工具方法 ====================

func (m *BDPan) NewFileList(files []*model.File) *FileList {
	var focused bool = true
	if m.FileListModelIsNotNil() {
		focused = m.fileListModel.Focused()
	}
	// 高度
	h := m.GetMidHeight() - lipgloss.Height(m.GetDirView())
	// 是否有多选文件
	selectors := m.GetSelectFilePaths()

	model := NewFileList(
		files, m.GetMidWidth(), h, selectors,
		FileListArg{
			Type:  FLTypeSelectCut,
			Files: m.GetCutSelectFiles(),
		},
	)
	// 检查之前是否聚焦
	if !focused {
		model.Blur()
	}
	return model
}

func (m *BDPan) EnableLoadingFileList() *BDPan {
	m.fileListViewState = false
	return m
}

func (m *BDPan) DisableLoadingFileList() *BDPan {
	m.fileListViewState = true
	return m
}

func (m *BDPan) IsLoadingFileList() bool {
	return !m.fileListViewState
}

func (m *BDPan) PanIsNil() bool {
	return m.pan == nil
}

func (m *BDPan) UserIsNil() bool {
	return m.user == nil
}

func (m *BDPan) FileListModelIsNotNil() bool {
	return m.fileListModel != nil
}

func (m *BDPan) FileListModelIsNil() bool {
	return m.fileListModel == nil
}

func (m *BDPan) FilesIsNotNil() bool {
	return m.GetCurrFiles() != nil && len(m.GetCurrFiles()) > 0
}

func (m *BDPan) CanSelectFile() bool {
	return m.FilesIsNotNil() && m.FileListModelIsNotNil()
}

// ==================== 布局尺寸 ====================

func (m *BDPan) GetMidWidth() int {
	w := m.GetWidth() / 2
	logger.Debugf("View GetMidWidth %d", w)
	return w
}

func (m *BDPan) GetMidHeight() int {
	height := m.GetHeight() - 1 - lipgloss.Height(m.GetMessageView())
	logger.Debugf("View GetMidHeight %d", height)
	return height
}

func (m *BDPan) GetLeftWidth() int {
	w := int(float32(m.GetWidth()) * 0.16)
	logger.Debugf("View GetLeftWidth %d", w)
	return w
}

func (m *BDPan) GetRightWidth() int {
	// 1 是因为 Left 会多出一个长度
	w := m.GetWidth() - m.GetMidWidth() - m.GetLeftWidth() - 1
	logger.Debugf("View GetRightWidth %d", w)
	return w
}

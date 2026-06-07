package terminal

import (
	"fmt"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wxnacy/bdpan-cli/internal/common"
	"github.com/wxnacy/bdpan-cli/internal/model"
)

type (
	TaskType   int
	TaskStatus int
)
type Ext any

const (
	TypeDelete TaskType = iota
	TypeDownload
	TypePaste
	TypeRename
	TaskAddQuick

	StatusWaiting TaskStatus = iota
	StatusRunning
	StatusSuccess
	StatusFailed
)

type TaskBinding struct {
	Title string
	Type  string
}

func NewTask(type_ TaskType, f *model.File) *Task {
	var fsid uint64
	if f != nil {
		fsid = f.FSID
	}
	idStr := fmt.Sprintf("%s%d", common.FormatNumberWithTrailingZeros(int(type_), 3), fsid)
	id, _ := strconv.Atoi(idStr)
	return &Task{
		ID:     id,
		File:   f,
		Type:   type_,
		Status: StatusWaiting,
	}
}

type Task struct {
	ID        int
	File      *model.File
	Files     []*model.File
	Dir       string
	Type      TaskType
	Binding   TaskBinding
	Status    TaskStatus
	IsConfirm bool
	err       error
	Data      Ext
	Ext       Ext
}

// GetTypeString 返回任务类型的可读字符串。
// 若类型未知，返回 error 而非 panic。
func (t Task) GetTypeString() (string, error) {
	if t.Binding.Title != "" {
		return t.Binding.Title, nil
	}
	switch t.Type {
	case TypeDelete:
		return "Delete", nil
	case TypePaste:
		return "Paste", nil
	case TypeDownload:
		return "Download", nil
	case TypeRename:
		return "Rename", nil
	case TaskAddQuick:
		return "Add Quick", nil
	}
	return "", fmt.Errorf("未知的任务类型: %d", t.Type)
}

// GetStatusString 返回任务状态的可读字符串。
// 若状态未知，返回 error 而非 panic。
func (t Task) GetStatusString() (string, error) {
	switch t.Status {
	case StatusWaiting:
		return "Waiting", nil
	case StatusRunning:
		return "Running", nil
	case StatusSuccess:
		return "Success", nil
	case StatusFailed:
		return "Failed", nil
	}
	return "", fmt.Errorf("未知的任务状态: %d", t.Status)
}

func (t Task) String() string {
	errStr := ""
	if t.err != nil {
		errStr = t.err.Error()
	}
	filename := ""
	if t.File != nil {
		filename = t.File.GetFilename()
	}
	typeStr, _ := t.GetTypeString()
	statusStr, _ := t.GetStatusString()
	return fmt.Sprintf(
		"%s: %s %s %s",
		typeStr,
		filename,
		statusStr,
		errStr,
	)
}

// ==================== 任务管理方法 ====================

// AddFileTask 为指定文件添加任务，若相同任务已存在则提示。
func (m *BDPan) AddFileTask(f *model.File, t TaskType) *Task {
	task := NewTask(t, f)
	_, exists := m.taskMap[task.ID]
	if exists {
		m.SetSomeTaskMessage()
	} else {
		m.taskMap[task.ID] = task
	}
	return task
}

// AddTask 添加一个绑定类型的任务，若相同任务已存在则提示。
func (m *BDPan) AddTask(b TaskBinding) *Task {
	task := &Task{
		ID:      int(time.Now().Unix()),
		Status:  StatusWaiting,
		Binding: b,
	}
	_, exists := m.taskMap[task.ID]
	if exists {
		m.SetSomeTaskMessage()
	} else {
		m.taskMap[task.ID] = task
	}
	return task
}

// AddOrAppendFileTask 添加文件任务，若同类型任务已存在则追加文件到已有任务。
func (m *BDPan) AddOrAppendFileTask(f *model.File, tt TaskType) *Task {
	var task *Task
	for _, t := range m.taskMap {
		if t.Type == tt {
			task = t
		}
	}
	if task == nil {
		task = m.AddFileTask(f, tt)
		task.Files = append(task.Files, f)
	} else {
		task.Files = append(task.Files, f)
	}
	return task
}

// GetTaskByType 获取指定类型的第一个有效任务（File 不为 nil）。
func (m *BDPan) GetTaskByType(tt TaskType) *Task {
	for _, t := range m.taskMap {
		if t.Type == tt && t.File != nil {
			return t
		}
	}
	return nil
}

// GetConfirmTasks 获取所有需要确认的任务列表。
func (m *BDPan) GetConfirmTasks() []*Task {
	tasks := make([]*Task, 0)
	for _, t := range m.taskMap {
		if t.IsConfirm {
			tasks = append(tasks, t)
		}
	}
	return tasks
}

// DoneTask 标记任务完成（成功或失败），从任务映射中移除并发送消息。
func (m *BDPan) DoneTask(t *Task, err error) tea.Cmd {
	t.Status = StatusSuccess
	if err != nil {
		t.Status = StatusFailed
		t.err = err
	}
	delete(m.taskMap, t.ID)
	return m.SendMessage("%s", t.String())
}

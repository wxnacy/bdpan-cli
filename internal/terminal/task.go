package terminal

import (
	"fmt"
	"strconv"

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

package logger

import (
	"fmt"
	"path/filepath"

	"github.com/sirupsen/logrus"
)

// TerminalFormatter 终端日志格式：MM-DD HH:MM:SS [LEVEL] 消息
// 级别标签使用 4 字符缩写（DEBG/INFO/WARN/ERRO），节省终端空间。
type TerminalFormatter struct{}

func (f *TerminalFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	timestamp := entry.Time.Format("01-02 15:04:05")
	level := formatTerminalLevel(entry.Level)
	return []byte(fmt.Sprintf("%s [%s] %s\n", timestamp, level, entry.Message)), nil
}

func formatTerminalLevel(level logrus.Level) string {
	switch level {
	case logrus.DebugLevel:
		return "DEBG"
	case logrus.InfoLevel:
		return "INFO"
	case logrus.WarnLevel:
		return "WARN"
	case logrus.ErrorLevel:
		return "ERRO"
	default:
		return "????"
	}
}

// FileFormatter 文件日志格式：YYYY-MM-DD HH:MM:SS [LEVEL] file.go:line 消息
// 级别标签使用完整名称，包含调用位置信息（per D-12）。
type FileFormatter struct{}

func (f *FileFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	timestamp := entry.Time.Format("2006-01-02 15:04:05")
	level := formatFileLevel(entry.Level)
	if entry.HasCaller() {
		file := filepath.Base(entry.Caller.File)
		return []byte(fmt.Sprintf("%s [%s] %s:%d %s\n", timestamp, level, file, entry.Caller.Line, entry.Message)), nil
	}
	return []byte(fmt.Sprintf("%s [%s] %s\n", timestamp, level, entry.Message)), nil
}

func formatFileLevel(level logrus.Level) string {
	switch level {
	case logrus.DebugLevel:
		return "DEBUG"
	case logrus.InfoLevel:
		return "INFO"
	case logrus.WarnLevel:
		return "WARN"
	case logrus.ErrorLevel:
		return "ERROR"
	default:
		return "????"
	}
}

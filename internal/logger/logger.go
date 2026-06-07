package logger

import (
	"runtime"

	"github.com/sirupsen/logrus"
)

// terminalLogger 终端日志实例，使用 TerminalFormatter 输出到 stdout。
// 级别标签使用 4 字符缩写（DEBG/INFO/WARN/ERRO）。
var terminalLogger *logrus.Logger

// fileLogger 文件日志实例，使用 FileFormatter 输出到日志文件。
// 启用 SetReportCaller(true) 收集 caller 信息，用于调试定位。
var fileLogger *logrus.Logger

// callerHook 调整 logrus 的 caller 信息，跳过包装函数帧。
type callerHook struct {
	skip int
}

func (h *callerHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *callerHook) Fire(entry *logrus.Entry) error {
	if entry.HasCaller() {
		// 调整 caller 信息，跳过包装函数帧
		_, file, line, ok := runtime.Caller(h.skip)
		if ok {
			entry.Caller.File = file
			entry.Caller.Line = line
		}
	}
	return nil
}

// GetLogger 返回终端日志实例（保持兼容性）。
// 终端日志使用 TerminalFormatter 格式。
func GetLogger() *logrus.Logger {
	return terminalLogger
}

// Debugf 记录调试级别日志，同时写入终端和文件。
// 用途：函数入口/出口、参数值、API 请求/响应详情。
func Debugf(format string, args ...interface{}) {
	if terminalLogger != nil {
		terminalLogger.Debugf(format, args...)
	}
	if fileLogger != nil {
		fileLogger.Debugf(format, args...)
	}
}

// Infof 记录信息级别日志，同时写入终端和文件。
// 用途：用户操作结果、关键业务节点。
func Infof(format string, args ...interface{}) {
	terminalLogger.Infof(format, args...)
	fileLogger.Infof(format, args...)
}

// Infoln 记录信息级别日志（无格式化），同时写入终端和文件。
func Infoln(args ...interface{}) {
	terminalLogger.Infoln(args...)
	fileLogger.Infoln(args...)
}

// Errorf 记录错误级别日志，同时写入终端和文件。
// 用途：不可恢复错误、异常详情。
func Errorf(format string, args ...interface{}) {
	terminalLogger.Errorf(format, args...)
	fileLogger.Errorf(format, args...)
}

// Warnf 记录警告级别日志，同时写入终端和文件。
// 用途：可恢复错误、降级处理。
func Warnf(format string, args ...interface{}) {
	terminalLogger.Warnf(format, args...)
	fileLogger.Warnf(format, args...)
}

// Deprecated: Printf 已废弃，请使用 output.Infof 替代。
// 该函数同时执行 fmt.Printf 和 Infof，导致终端输出不受 --verbose 控制。
func Printf(format string, args ...any) {
	terminalLogger.Infof(format, args...)
	fileLogger.Infof(format, args...)
}

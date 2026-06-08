package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/go-bdpan"
	"github.com/wxnacy/go-tools"
)

// Init 初始化日志系统。
// 创建两个独立的 logrus 实例：terminalLogger（终端简化格式）和 fileLogger（文件完整格式）。
// terminalLogger 使用 TerminalFormatter 输出到 stdout，
// fileLogger 使用 FileFormatter（含 caller 信息）输出到日志文件。
func Init() error {
	// 终端 logger：简化格式 MM-DD HH:MM:SS [LEVEL] 消息
	terminalLogger = logrus.New()
	terminalLogger.SetFormatter(&TerminalFormatter{})
	terminalLogger.SetLevel(logrus.InfoLevel)
	terminalLogger.SetOutput(os.Stdout)

	// 文件 logger：完整格式 YYYY-MM-DD HH:MM:SS [LEVEL] file.go:line 消息
	fileLogger = logrus.New()
	fileLogger.SetFormatter(&FileFormatter{})
	fileLogger.SetReportCaller(true) // 启用 caller 信息收集（per D-12）
	fileLogger.SetLevel(logrus.InfoLevel)
	// 添加 hook 调整 caller 信息，跳过包装函数帧（logger.go -> 实际调用者）
	// hook 会自动从调用栈中找到实际调用者，跳过 logger 包和 logrus 内部帧
	fileLogger.AddHook(&callerHook{})

	// 设置文件输出
	err := SetLogFile()
	if err != nil {
		return err
	}

	// 同时配置 go-bdpan SDK logger 写入同一日志文件
	logPath, err := config.GetLogFile()
	if err == nil {
		bdpan.SetOutputFile(logPath)
	}

	return nil
}

// SetLogLevel 设置日志级别，同时操作终端和文件 logger。
func SetLogLevel(level logrus.Level) {
	if terminalLogger != nil {
		terminalLogger.SetLevel(level)
	}
	if fileLogger != nil {
		fileLogger.SetLevel(level)
	}
}

// SetLogFile 设置日志文件输出。
// fileLogger 使用 rotatelogs 实现按日期轮转，保留 7 天（per D-15）。
// terminalLogger 始终输出到 stdout，不受此函数影响。
func SetLogFile() error {
	logPath, err := config.GetLogFile()
	if err != nil {
		return fmt.Errorf("获取日志路径失败: %w", err)
	}
	tools.DirExistsOrCreate(filepath.Dir(logPath))
	// 设置按日期分割日志，最多保留 7 天（per D-15）
	logf, err := rotatelogs.New(
		logPath+".%Y%m%d",
		rotatelogs.WithLinkName(logPath),
		rotatelogs.WithRotationTime(24*time.Hour),
		rotatelogs.WithRotationCount(7),
	)
	if err != nil {
		return fmt.Errorf("创建日志轮转失败: %w", err)
	}
	// 仅设置 fileLogger 的输出，terminalLogger 始终输出到 stdout
	fileLogger.SetOutput(logf)
	return nil
}

// SetFileOnly 设置仅文件输出（交互式模式使用）。
// 交互式模式下停止 terminalLogger 的终端输出（避免破坏 TUI 界面），
// fileLogger 继续写文件。
func SetFileOnly() error {
	if terminalLogger != nil {
		terminalLogger.SetOutput(io.Discard)
	}
	return nil
}

// ClearLogFile 恢复终端输出。
// 将 terminalLogger 输出恢复为 stdout，fileLogger 输出恢复为 stdout。
func ClearLogFile() {
	if terminalLogger != nil {
		terminalLogger.SetOutput(os.Stdout)
	}
	if fileLogger != nil {
		fileLogger.SetOutput(os.Stdout)
	}
}

// SuppressTerminal 暂时停止终端日志输出（保留文件日志）。
// 用于需要精确控制终端光标位置的场景（如倒计时）。
func SuppressTerminal() {
	if terminalLogger != nil {
		terminalLogger.SetOutput(io.Discard)
	}
}

// RestoreTerminal 恢复终端日志输出。
func RestoreTerminal() {
	if terminalLogger != nil {
		terminalLogger.SetOutput(os.Stdout)
	}
}

// output 包提供用户友好的终端输出函数。
// 所有函数同时输出到终端（带符号前缀）和日志文件。
// 交互式模式下仅写日志文件，不输出到终端。
//
// 与 logger 包的区别：
//   - logger 包：调试日志，受 --verbose 控制，包含时间戳和级别标签
//   - output 包：用户输出，始终显示，不包含时间戳和级别标签，使用符号前缀
package output

import (
	"fmt"
	"os"
	"sync"

	"github.com/wxnacy/bdpan-cli/internal/logger"
)

var (
	interactiveMode bool
	modeMu          sync.RWMutex
)

// SetInteractiveMode 设置交互式模式。
// 交互式模式下，output 函数不输出到终端，仅写日志文件。
// 用于 Bubble Tea TUI 模式，避免 fmt.Println 破坏 TUI 界面。
func SetInteractiveMode(enabled bool) {
	modeMu.Lock()
	defer modeMu.Unlock()
	interactiveMode = enabled
}

// isInteractive 读取交互式模式状态。
func isInteractive() bool {
	modeMu.RLock()
	defer modeMu.RUnlock()
	return interactiveMode
}

// Infof 输出信息性消息。
// 无前缀，用途：操作进度、状态说明（如"正在查找文件"、"开始下载文件夹"）。
// 非交互模式下输出到终端，同时记录到日志文件。
func Infof(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	if !isInteractive() {
		fmt.Fprintln(os.Stdout, msg)
	}
	logger.WriteToFileOnly("INFO", format, args...)
}

// Successf 输出成功消息（带 ✓ 前缀）。
// 用途：操作成功确认（如"✓ 文件下载完成"）。
// 非交互模式下输出到终端（绿色），同时记录到日志文件。
func Successf(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	if !isInteractive() {
		fmt.Fprintf(os.Stdout, "\033[32m✓ %s\033[0m\n", msg)
	}
	logger.WriteToFileOnly("INFO", "✓ "+format, args...)
}

// Errorf 输出错误消息（带 ✗ 前缀）。
// 用途：操作失败提示（如"✗ 下载已取消"）。
// 非交互模式下输出到终端（红色），同时记录到日志文件。
func Errorf(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	if !isInteractive() {
		fmt.Fprintf(os.Stdout, "\033[31m✗ %s\033[0m\n", msg)
	}
	logger.WriteToFileOnly("ERROR", "✗ "+format, args...)
}

// Warnf 输出警告消息（带 ⚠ 前缀）。
// 用途：可恢复警告（如"⚠ 登录过期，请重新登录"）。
// 非交互模式下输出到终端（黄色），同时记录到日志文件。
func Warnf(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	if !isInteractive() {
		fmt.Fprintf(os.Stdout, "\033[33m⚠ %s\033[0m\n", msg)
	}
	logger.WriteToFileOnly("WARN", "⚠ "+format, args...)
}

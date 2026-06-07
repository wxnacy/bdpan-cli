package logger

import (
	"fmt"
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
// 设置日志文件输出，若获取日志路径失败则返回 error。
func Init() error {
	return SetLogFile()
}

func SetLogLevel(level logrus.Level) {
	bdpan.SetLogLevel(level)
}

// SetLogFile 设置日志文件输出。
// 获取日志路径失败或创建日志轮转失败时返回 error。
func SetLogFile() error {
	logPath, err := config.GetLogFile()
	if err != nil {
		return fmt.Errorf("获取日志路径失败: %w", err)
	}
	tools.DirExistsOrCreate(filepath.Dir(logPath))
	// 设置按日期分割日志，最多十个文件
	logf, err := rotatelogs.New(
		logPath+".%Y%m%d",
		rotatelogs.WithLinkName(logPath),
		rotatelogs.WithRotationTime(24*time.Hour),
		rotatelogs.WithRotationCount(10),
	)
	if err != nil {
		return fmt.Errorf("创建日志轮转失败: %w", err)
	}
	GetLogger().SetOutput(logf)
	return nil
}

func ClearLogFile() {
	GetLogger().SetOutput(os.Stdout)
}

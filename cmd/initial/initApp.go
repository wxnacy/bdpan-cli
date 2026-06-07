package initial

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/handler"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/go-tools"
)

// InitApp 初始化应用配置和日志系统。
// 返回 error 而非 panic，由调用方决定如何处理初始化失败。
func InitApp() error {
	begin := time.Now()
	if err := initConfig(); err != nil {
		return err
	}

	// 初始化日志
	if err := logger.Init(); err != nil {
		return fmt.Errorf("初始化日志失败: %w", err)
	}
	if cfg, err := config.Get(); err == nil {
		logger.Debugf("Init Config %#v time used %v", cfg, time.Since(begin))
	}
	return nil
}

// initConfig 初始化配置文件。
// 返回 error 而非 panic，由调用方决定如何处理配置初始化失败。
func initConfig() error {
	req, err := handler.GetRequest()
	if err != nil {
		return fmt.Errorf("获取请求上下文失败: %w", err)
	}
	configPath, err := req.GetConfigPath()
	if err != nil {
		return fmt.Errorf("获取配置路径失败: %w", err)
	}
	config.SetConfigPath(configPath)

	if errConfig := config.Init(configPath); errConfig != nil {
		return fmt.Errorf("初始化配置失败: %w", errConfig)
	}
	if cacheDir, err := config.GetCacheDir(); err == nil {
		tools.DirExistsOrCreate(cacheDir)
	}
	if logFile, err := config.GetLogFile(); err == nil {
		tools.DirExistsOrCreate(filepath.Dir(logFile))
	}
	return nil
}

package initial

import (
	"path/filepath"
	"time"

	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/handler"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/go-tools"
)

// InitApp initial app configuration
func InitApp() {
	begin := time.Now()
	initConfig()

	// initial logger
	logger.Init()
	if cfg, err := config.Get(); err == nil {
		logger.Debugf("Init Config %#v time used %v", cfg, time.Since(begin))
	}
}

func initConfig() {
	req, err := handler.GetRequest()
	if err != nil {
		panic("init config error: " + err.Error())
	}
	configPath, err := req.GetConfigPath()
	if err != nil {
		panic("init config error: " + err.Error())
	}
	config.SetConfigPath(configPath)

	errConfig := config.Init(configPath)
	if errConfig != nil {
		panic("init config error: " + errConfig.Error())
	}
	if cacheDir, err := config.GetCacheDir(); err == nil {
		tools.DirExistsOrCreate(cacheDir)
	}
	if logFile, err := config.GetLogFile(); err == nil {
		tools.DirExistsOrCreate(filepath.Dir(logFile))
	}
}

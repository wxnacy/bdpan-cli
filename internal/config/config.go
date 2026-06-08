package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mitchellh/go-homedir"
	"github.com/spf13/viper"
	"github.com/wxnacy/bdpan-cli/internal/utils"
)

var (
	configPath string
	configYml  = []byte(`
app:
    name: bdpan
    scope: basic,netdisk
data_dir: "~/.local/share/bdpan"
`)
	initOnce sync.Once
)

// 初始化配置
// 功能需求:
// - 如果 config 变量有值，直接返回
// - 初始化的过程使用 sync.Once 保证只做一次
// - 先通过 configYml 加载配置 config
// - 如果 configFile 地址存在
//   - 如果内容不是 Yml 配置，则报错
//   - 是配置文件，则对 config 进行合并，字段值以文件中优先
//
// - *_dir/*_file 后缀的字段，使用 homedir.Expand 做 ~/ 地址开头解析
// - 如果 DataDir 为空，需要使用 utils.GetUserDataRoot 获取默认值
//
// 单元测试见本包 _test
func Init(configFile string) error {
	if config != nil {
		return nil
	}
	var initErr error
	initOnce.Do(func() {
		vip := viper.New()
		// 1) 载入内置默认配置
		vip.SetConfigType("yaml")
		if err := vip.ReadConfig(bytes.NewBuffer(configYml)); err != nil {
			initErr = err
			return
		}

		// 2) 合并外部配置（若存在）
		if configFile != "" {
			// 如果文件存在则尝试合并
			if info, err := os.Stat(configFile); err == nil && !info.IsDir() {
				ext := strings.ToLower(filepath.Ext(configFile))
				if ext != ".yml" && ext != ".yaml" {
					initErr = fmt.Errorf("config file must be .yml or .yaml, got: %s", ext)
					return
				}
				vip.SetConfigFile(configFile)
				if err := vip.MergeInConfig(); err != nil {
					initErr = err
					return
				}
			} else if err != nil && !os.IsNotExist(err) {
				initErr = err
				return
			}
		}

		// 3) 反序列化到全局 config
		cfg := &Config{}
		if err := vip.Unmarshal(&cfg); err != nil {
			initErr = err
			return
		}

		// 4) DataDir 默认与路径展开（使用 utils.GetUserDataRoot）
		if strings.TrimSpace(cfg.DataDir) == "" {
			if root, err := utils.GetUserDataRoot(); err == nil {
				cfg.DataDir = root
			} else {
				initErr = err
				return
			}
		}
		if expanded, err := homedir.Expand(cfg.DataDir); err == nil {
			cfg.DataDir = expanded
		} else {
			initErr = err
			return
		}

		// 5) 设置全局
		config = cfg
	})
	return initErr
}

func SetConfigPath(path string) {
	// logger.Debugf("set config path: %s", path)
	configPath = path
}

func GetConfigPath() string {
	// logger.Debugf("config path: %s", configPath)
	return configPath
}

func GetDefaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "bdpan-cli", "config.yml"), nil
}

// GetLogFile 返回日志文件路径。
// 若配置未初始化，返回 error。
func GetLogFile() (string, error) {
	cfg, err := Get()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg.DataDir, "log", "bdpan.log"), nil
}

// GetDBFile 返回 SQLite 数据库文件 DSN。
// 若配置未初始化，返回 error。
func GetDBFile() (string, error) {
	// SQLite DSN 参数说明:
	// - _journal_mode=wal: 启用 WAL 模式，支持多读少写并发
	// - _synchronous=normal: 配合 WAL 使用，平衡性能与安全
	// - _busy_timeout=5000: 等待锁超时 5 秒，避免 "database is locked" 错误
	// - _foreign_keys=on: 启用外键约束
	// - mode=rwc: 读写模式，不存在时创建
	// - check_same_thread=false: 允许跨线程使用（mattn/go-sqlite3）
	//
	// 安全性说明（CLI 场景）:
	// - bdpan 是 CLI 工具，单进程运行，并发写入场景有限
	// - WAL 模式 + busy_timeout=5000 足以应对偶尔的并发访问
	// - check_same_thread=false 是 mattn/go-sqlite3 的要求，Go 的 goroutine
	//   调度不会导致真正的多线程并发写入（SQLite 的串行化写入由 WAL 保证）
	// - 如需更高并发保证，可考虑 v2 阶段切换到 modernc.org/sqlite（纯 Go 实现）
	cfg, err := Get()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg.DataDir, "bdpan.db?_journal_mode=wal&_synchronous=normal&_busy_timeout=5000&_foreign_keys=on&mode=rwc&check_same_thread=false"), nil
}

// GetCacheDir 获取缓存目录。
// 若配置未初始化，返回 error。
func GetCacheDir() (string, error) {
	cfg, err := Get()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg.DataDir, "cache"), nil
}

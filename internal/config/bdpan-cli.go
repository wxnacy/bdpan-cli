package config

import (
	"fmt"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

var config *Config

// defaultHiddenFields 是 Show() 默认隐藏的字段列表（防御性编程，与原 sponge conf.Show 行为一致）
var defaultHiddenFields = []string{"dsn", "password", "pwd"}

// Show 将全局配置序列化为 YAML 格式字符串，并隐藏敏感字段。
// hiddenFields 参数指定额外需要隐藏的字段名（与默认隐藏列表合并）。
// 若 config 为 nil 或序列化失败，返回空字符串。
func Show(hiddenFields ...string) string {
	if config == nil {
		return ""
	}
	data, err := yaml.Marshal(config)
	if err != nil {
		return ""
	}

	// 合并默认隐藏字段和调用方指定的隐藏字段
	// 先拷贝默认列表，避免 append 修改全局 defaultHiddenFields 的底层数组
	allHidden := append(append([]string{}, defaultHiddenFields...), hiddenFields...)
	if len(allHidden) == 0 {
		return string(data)
	}

	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		for _, field := range allHidden {
			// 匹配行首字段名（YAML key 格式：field: value）
			if strings.HasPrefix(trimmed, field+":") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					lines[i] = parts[0] + ": \"******\""
				}
				break
			}
		}
	}
	return strings.Join(lines, "\n")
}

// Get 返回全局配置实例。
// 若配置未初始化（Init 未调用），返回 error 而非 panic。
func Get() (*Config, error) {
	if config == nil {
		return nil, fmt.Errorf("配置未初始化，请先运行 bdpan login")
	}
	return config, nil
}

func Set(conf *Config) {
	config = conf
}

type Config struct {
	App     App    `yaml:"app" json:"app"`
	DataDir string `yaml:"data_dir" json:"data_dir" mapstructure:"data_dir"`
}

type App struct {
	Name  string `yaml:"name" json:"name"`
	Scope string `yaml:"scope" json:"scope"`
}

package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mitchellh/go-homedir"
)

type Access struct {
	AccessToken      string `yaml:"accessToken" json:"accessToken"`
	ExpiresIn        int    `yaml:"expiresIn" json:"expiresIn"`
	RefreshTimestamp int    `yaml:"refreshTimestamp" json:"refreshTimestamp"`
	RefreshToken     string `yaml:"refreshToken" json:"refreshToken"`
}

func (a *Access) IsNil() bool {
	if a.AccessToken == "" ||
		a.ExpiresIn == 0 ||
		a.RefreshToken == "" {
		return true
	}
	return false
}

func (a *Access) IsExpired() bool {
	if a.IsNil() || int(time.Now().Unix()) > a.RefreshTimestamp {
		return true
	}
	return false
}

func getAccessPath() (string, error) {
	cfg, err := Get()
	if err != nil {
		return "", err
	}
	if cfg.DataDir == "" {
		return "", fmt.Errorf("配置中 data_dir 为空")
	}
	p := filepath.Join(cfg.DataDir, "access.json")
	return homedir.Expand(p)
}

func SaveAccess(a Access) error {
	path, err := getAccessPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func GetAccess() (*Access, error) {
	path, err := getAccessPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var a Access
	err = json.Unmarshal(data, &a)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func GetAccessToken() string {
	a, err := GetAccess()
	if err != nil {
		return ""
	}
	return a.AccessToken
}

// DeleteAccess 删除本地 access.json 文件。
//
// 实现逻辑：
//   - 通过 getAccessPath() 获取 access.json 路径（复用现有逻辑）
//   - 文件不存在时返回 nil（幂等，不报错）
//   - 文件存在时调用 os.Remove 删除
//   - 删除失败时返回 error，由调用方决定如何处理
//
// 安全说明：access.json 包含用户的 access token 和 refresh token，
// 登出时必须彻底删除以防止 token 泄露（T-09-01）。
func DeleteAccess() error {
	path, err := getAccessPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(path)
}

// main_test.go 提供 handler 包测试的全局初始化。
//
// TestMain 在所有测试之前运行，初始化 config 包（使用临时目录），
// 确保 CmdLogin、saveDeviceToken 等依赖 config 的测试可以正常运行。
package handler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/logger"
)

// testConfigDir 是测试用的临时配置目录，在 TestMain 中创建，整个测试进程生命周期内有效。
var testConfigDir string

func TestMain(m *testing.M) {
	// 创建共享的临时目录（不使用 t.TempDir，因为 TestMain 没有 t）
	// 整个测试进程结束后由 OS 清理
	tmpDir, err := os.MkdirTemp("", "bdpan-handler-test-*")
	if err != nil {
		panic("创建测试临时目录失败: " + err.Error())
	}
	testConfigDir = tmpDir

	configDir := filepath.Join(tmpDir, ".config", "bdpan-cli")
	os.MkdirAll(configDir, 0o755)

	dataDir := filepath.Join(tmpDir, ".local", "share", "bdpan")
	os.MkdirAll(dataDir, 0o755)

	// 创建 config.yml
	configYml := "app:\n  name: bdpan\n  scope: basic,netdisk\ndata_dir: " + dataDir + "\n"
	configPath := filepath.Join(configDir, "config.yml")
	os.WriteFile(configPath, []byte(configYml), 0o644)

	// 创建 credential.json
	cred := config.Credential{
		AppID:     12345,
		AppKey:    "test-app-key",
		SecretKey: "test-secret-key",
	}
	credData, _ := json.Marshal(cred)
	os.WriteFile(filepath.Join(dataDir, "credential.json"), credData, 0o644)

	// 创建 access.json（未过期）
	access := config.Access{
		AccessToken:      "valid-test-token",
		ExpiresIn:        3600,
		RefreshTimestamp: int(time.Now().Unix()) + 3600,
		RefreshToken:     "test-refresh-token",
	}
	accessData, _ := json.Marshal(access)
	os.WriteFile(filepath.Join(dataDir, "access.json"), accessData, 0o644)

	// 初始化 config 包（sync.Once，仅此一次）
	config.Init(configPath)

	// 初始化 logger 包（依赖 config，用于 UploadDir/UploadFile 等调用 logger.Infof 的函数）
	logger.Init()

	// 运行所有测试
	code := m.Run()

	// 清理临时目录
	os.RemoveAll(tmpDir)
	os.Exit(code)
}

package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSaveCredential_Permission 验证 SaveCredential 写入的文件权限为 0600（仅 owner 可读写）。
// 这是 SEC-02 需求的自动化验证。
func TestSaveCredential_Permission(t *testing.T) {
	resetConfigState()

	// 创建临时目录作为 DataDir
	tmpDir := t.TempDir()
	cfgContent := "data_dir: \"" + tmpDir + "\"\n"
	cfgPath := filepath.Join(tmpDir, "config.yml")
	if err := os.WriteFile(cfgPath, []byte(cfgContent), 0o600); err != nil {
		t.Fatalf("写入临时配置文件失败: %v", err)
	}

	if err := Init(cfgPath); err != nil {
		t.Fatalf("Init 失败: %v", err)
	}

	// 构造测试 Credential 数据
	cred := Credential{
		AppID:     12345,
		AppKey:    "test-app-key",
		SecretKey: "test-secret-key",
		SignKey:   "test-sign-key",
	}

	// 调用 SaveCredential 写入文件
	if err := SaveCredential(cred); err != nil {
		t.Fatalf("SaveCredential 失败: %v", err)
	}

	// 验证文件权限为 0600
	credPath := filepath.Join(tmpDir, "credential.json")
	info, err := os.Stat(credPath)
	if err != nil {
		t.Fatalf("Stat credential.json 失败: %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0o600 {
		t.Errorf("期望文件权限 0600，实际为 %04o", perm)
	}
}

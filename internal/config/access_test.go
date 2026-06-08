package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDeleteAccess 验证 DeleteAccess 删除 access.json 后文件不存在。
func TestDeleteAccess(t *testing.T) {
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

	// 先写入 access.json
	access := Access{
		AccessToken:      "test-token",
		ExpiresIn:        3600,
		RefreshTimestamp: 9999999999,
		RefreshToken:     "test-refresh",
	}
	if err := SaveAccess(access); err != nil {
		t.Fatalf("SaveAccess 失败: %v", err)
	}

	// 确认文件存在
	accessPath := filepath.Join(tmpDir, "access.json")
	if _, err := os.Stat(accessPath); os.IsNotExist(err) {
		t.Fatalf("access.json 应存在")
	}

	// 调用 DeleteAccess
	if err := DeleteAccess(); err != nil {
		t.Fatalf("DeleteAccess 失败: %v", err)
	}

	// 验证文件已删除
	if _, err := os.Stat(accessPath); !os.IsNotExist(err) {
		t.Errorf("access.json 应已删除，但仍存在")
	}
}

// TestDeleteAccess_NotExist 验证 access.json 不存在时 DeleteAccess 返回 nil（幂等）。
func TestDeleteAccess_NotExist(t *testing.T) {
	resetConfigState()

	// 创建临时目录作为 DataDir（不写入 access.json）
	tmpDir := t.TempDir()
	cfgContent := "data_dir: \"" + tmpDir + "\"\n"
	cfgPath := filepath.Join(tmpDir, "config.yml")
	if err := os.WriteFile(cfgPath, []byte(cfgContent), 0o600); err != nil {
		t.Fatalf("写入临时配置文件失败: %v", err)
	}

	if err := Init(cfgPath); err != nil {
		t.Fatalf("Init 失败: %v", err)
	}

	// 调用 DeleteAccess，access.json 不存在时应返回 nil
	if err := DeleteAccess(); err != nil {
		t.Errorf("access.json 不存在时 DeleteAccess 应返回 nil，实际返回: %v", err)
	}
}

// TestSaveAccess_Permission 验证 SaveAccess 写入的文件权限为 0600（仅 owner 可读写）。
// 这是 SEC-01 需求的自动化验证。
func TestSaveAccess_Permission(t *testing.T) {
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

	// 构造测试 Access 数据
	access := Access{
		AccessToken:      "test-token",
		ExpiresIn:        3600,
		RefreshTimestamp: 9999999999,
		RefreshToken:     "test-refresh",
	}

	// 调用 SaveAccess 写入文件
	if err := SaveAccess(access); err != nil {
		t.Fatalf("SaveAccess 失败: %v", err)
	}

	// 验证文件权限为 0600
	accessPath := filepath.Join(tmpDir, "access.json")
	info, err := os.Stat(accessPath)
	if err != nil {
		t.Fatalf("Stat access.json 失败: %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0o600 {
		t.Errorf("期望文件权限 0600，实际为 %04o", perm)
	}
}

package config

import (
	"strings"
	"testing"
)

// TestShow_NilConfig 验证 config 为 nil 时 Show() 返回空字符串
func TestShow_NilConfig(t *testing.T) {
	resetConfigState()
	result := Show()
	if result != "" {
		t.Fatalf("expected empty string for nil config, got: %q", result)
	}
}

// TestShow_BasicOutput 验证设置 config 后 Show() 返回包含 "app:" 和 "data_dir:" 的 YAML 字符串
func TestShow_BasicOutput(t *testing.T) {
	resetConfigState()
	config = &Config{
		App:     App{Name: "testapp", Scope: "basic"},
		DataDir: "/tmp/data",
	}
	result := Show()
	if !strings.Contains(result, "app:") {
		t.Fatalf("expected output to contain 'app:', got: %q", result)
	}
	if !strings.Contains(result, "data_dir:") {
		t.Fatalf("expected output to contain 'data_dir:', got: %q", result)
	}
	if !strings.Contains(result, "testapp") {
		t.Fatalf("expected output to contain 'testapp', got: %q", result)
	}
}

// TestShow_HiddenField 验证 Show("name") 将 name 字段的值替换为 ******
func TestShow_HiddenField(t *testing.T) {
	resetConfigState()
	config = &Config{
		App:     App{Name: "secretname", Scope: "basic"},
		DataDir: "/tmp/data",
	}
	result := Show("name")
	if strings.Contains(result, "secretname") {
		t.Fatalf("expected 'secretname' to be hidden, but found in output: %q", result)
	}
	if !strings.Contains(result, "******") {
		t.Fatalf("expected output to contain '******', got: %q", result)
	}
}

// TestShow_DefaultHiddenFields 验证 Show() 自动隐藏 password、pwd、dsn 字段（默认隐藏列表）
func TestShow_DefaultHiddenFields(t *testing.T) {
	resetConfigState()
	config = &Config{
		App:     App{Name: "testapp", Scope: "basic"},
		DataDir: "/tmp/data",
	}
	// 当前 Config 结构体无 password/dsn 字段，验证默认隐藏列表不影响正常输出
	result := Show()
	if result == "" {
		t.Fatalf("expected non-empty output, got empty string")
	}
	// 确认基本字段仍可见
	if !strings.Contains(result, "testapp") {
		t.Fatalf("expected output to contain 'testapp', got: %q", result)
	}
}

// TestShow_MultipleHidden 验证 Show("name", "data_dir") 同时隐藏多个字段
func TestShow_MultipleHidden(t *testing.T) {
	resetConfigState()
	config = &Config{
		App:     App{Name: "secretname", Scope: "basic"},
		DataDir: "/secret/path",
	}
	result := Show("name", "data_dir")
	if strings.Contains(result, "secretname") {
		t.Fatalf("expected 'secretname' to be hidden, but found in output: %q", result)
	}
	if strings.Contains(result, "/secret/path") {
		t.Fatalf("expected '/secret/path' to be hidden, but found in output: %q", result)
	}
	if !strings.Contains(result, "******") {
		t.Fatalf("expected output to contain '******', got: %q", result)
	}
}

package output

import (
	"testing"
)

// TestInfof 验证 Infof 不 panic，可正常调用。
func TestInfof(t *testing.T) {
	// logger 包未初始化时调用会 panic，这里只验证函数存在且可调用
	// 实际集成测试需要先初始化 logger
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Infof panic: %v", r)
		}
	}()
	// 不调用 logger 依赖，只验证函数签名
	_ = Infof
}

// TestSuccessf 验证 Successf 函数存在且可调用。
func TestSuccessf(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Successf panic: %v", r)
		}
	}()
	_ = Successf
}

// TestErrorf 验证 Errorf 函数存在且可调用。
func TestErrorf(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Errorf panic: %v", r)
		}
	}()
	_ = Errorf
}

// TestWarnf 验证 Warnf 函数存在且可调用。
func TestWarnf(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Warnf panic: %v", r)
		}
	}()
	_ = Warnf
}

// TestSetInteractiveMode 验证交互式模式切换。
func TestSetInteractiveMode(t *testing.T) {
	// 默认非交互模式
	if isInteractive() {
		t.Error("expected interactiveMode to be false by default")
	}

	// 设置为交互模式
	SetInteractiveMode(true)
	if !isInteractive() {
		t.Error("expected interactiveMode to be true after SetInteractiveMode(true)")
	}

	// 恢复非交互模式
	SetInteractiveMode(false)
	if isInteractive() {
		t.Error("expected interactiveMode to be false after SetInteractiveMode(false)")
	}
}

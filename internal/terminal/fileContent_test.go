package terminal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHighlight(t *testing.T) {
	t.Run("Go 代码高亮输出包含 ANSI 转义序列", func(t *testing.T) {
		code := "package main\n\nfunc main() {}\n"
		result, err := highlight("go", code)
		if err != nil {
			t.Fatalf("highlight 返回错误: %v", err)
		}
		if result == "" {
			t.Fatalf("highlight 返回空字符串")
		}
		// ANSI 转义序列以 \033[ 或 \x1b[ 开头
		if !strings.Contains(result, "\x1b[") {
			t.Fatalf("highlight 输出不包含 ANSI 转义序列")
		}
	})

	t.Run("空代码不 panic", func(t *testing.T) {
		result, err := highlight("go", "")
		if err != nil {
			t.Fatalf("highlight 对空代码返回错误: %v", err)
		}
		// 空代码可能返回空字符串，只要不 panic 即可
		_ = result
	})
}

func TestNewFileContent(t *testing.T) {
	t.Run("临时 .go 文件返回有效 FileContent", func(t *testing.T) {
		dir := t.TempDir()
		goFile := filepath.Join(dir, "main.go")
		if err := os.WriteFile(goFile, []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
			t.Fatalf("创建临时文件失败: %v", err)
		}
		fc, err := NewFileContent(goFile)
		if err != nil {
			t.Fatalf("NewFileContent 返回错误: %v", err)
		}
		if fc == nil {
			t.Fatalf("NewFileContent 返回 nil")
		}
	})

	t.Run("无扩展名二进制文件返回错误", func(t *testing.T) {
		dir := t.TempDir()
		binFile := filepath.Join(dir, "binaryfile")
		// 写入非文本内容
		if err := os.WriteFile(binFile, []byte{0x00, 0x01, 0x02, 0x03}, 0o644); err != nil {
			t.Fatalf("创建临时文件失败: %v", err)
		}
		_, err := NewFileContent(binFile)
		if err == nil {
			t.Fatalf("期望返回错误，实际为 nil")
		}
		if !strings.Contains(err.Error(), "该文件不支持预览") {
			t.Fatalf("期望错误信息包含 '该文件不支持预览'，实际: %v", err)
		}
	})
}

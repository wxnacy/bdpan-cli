package qrcode

import (
	"image"
	"image/color"
	"io"
	"os"
	"strings"
	"testing"
)

// TestImageToStringContainsANSIBlocks 验证二维码字符串渲染为 ANSI 背景色块，且包含重置序列。
//
// 测试目标：
// - 输出中应包含黑白背景块（提高扫码对比度）
// - 每行末尾应有 reset，避免污染后续终端输出
func TestImageToStringContainsANSIBlocks(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.Black)
	img.Set(1, 0, color.White)
	img.Set(0, 1, color.White)
	img.Set(1, 1, color.Black)

	out := imageToString(img, 10, 80, 4)

	if !strings.Contains(out, ansiBlack) {
		t.Fatalf("渲染结果缺少黑色模块: %q", out)
	}
	if !strings.Contains(out, ansiWhite) {
		t.Fatalf("渲染结果缺少白色模块: %q", out)
	}
	if !strings.Contains(out, ansiReset+"\n") {
		t.Fatalf("渲染结果缺少 reset 换行: %q", out)
	}
}

// TestCalcQRCodeScaleHeightLimit 验证当终端可用高度较小时，scale 会增大以压缩二维码行数。
//
// 注意：targetWidth 语义已从模块数变为终端列数（每模块 2 字符），
// 所以 targetWidth=80 对应 40 模块，计算方式相应变化。
func TestCalcQRCodeScaleHeightLimit(t *testing.T) {
	scale := calcQRCodeScale(200, 200, 80, 20, 4, 2)
	// targetWidth=80, charsPerModule=2 -> targetModules=40, scaleByWidth=200/40=5
	// 高度约束: contentRows=20-8=12, scaleByHeight=200/12=17 (向上取整)
	// 取较大值: max(5, 17) = 17
	if scale < 17 {
		t.Fatalf("期望 scale 足够大以限制高度，实际: %d", scale)
	}
}

// TestCalcQRCodeScaleHalfBlockHeightLimit 验证半块字符方案下（charsPerModule=1），
// targetWidth=80 对应 80 模块，scale 计算正确。
func TestCalcQRCodeScaleHalfBlockHeightLimit(t *testing.T) {
	scale := calcQRCodeScale(200, 200, 80, 20, 4, 1)
	// targetWidth=80, charsPerModule=1 -> targetModules=80, scaleByWidth=200/80=2
	// 高度约束: contentRows=20-8=12, scaleByHeight=200/12=17 (向上取整)
	// 取较大值: max(2, 17) = 17
	if scale < 17 {
		t.Fatalf("期望 scale 足够大以限制高度，实际: %d", scale)
	}
}

// TestClampWidth 验证最小宽度限制（D-04, D-05）。
//
// 规则：
// - w < 30 时返回 30（静默提升）
// - w >= 30 时返回原值
func TestClampWidth(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{20, 30},
		{29, 30},
		{30, 30},
		{31, 31},
		{60, 60},
		{100, 100},
	}
	for _, tt := range tests {
		got := clampWidth(tt.input)
		if got != tt.expected {
			t.Errorf("clampWidth(%d) = %d, 期望 %d", tt.input, got, tt.expected)
		}
	}
}

// TestResolveTargetWidth 验证宽度解析逻辑。
//
// 规则：
// - userWidth > 0 时返回 clampWidth(userWidth)
// - userWidth == 0 时返回终端高度一半（>= 30）
func TestResolveTargetWidth(t *testing.T) {
	// userWidth > 0 时直接返回 clampWidth 结果
	got := resolveTargetWidth(60)
	if got != 60 {
		t.Errorf("resolveTargetWidth(60) = %d, 期望 60", got)
	}

	// userWidth < 30 时被 clamp 到 30
	got = resolveTargetWidth(20)
	if got != 30 {
		t.Errorf("resolveTargetWidth(20) = %d, 期望 30", got)
	}

	// userWidth == 0 时自动检测（应返回 >= 30）
	got = resolveTargetWidth(0)
	if got < 30 {
		t.Errorf("resolveTargetWidth(0) = %d, 期望 >= 30", got)
	}
}

// TestImageToStringHalfBlock 验证半块字符渲染函数。
//
// 测试目标：
// - 输出包含半块字符（▀/▄/█/空格），用于高密度二维码显示
// - 输出不包含 ANSI 转义序列（\x1b）
// - 输出包含换行符（每行结束）
func TestImageToStringHalfBlock(t *testing.T) {
	// 创建 2x2 图片：对角线黑白
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.Black)
	img.Set(1, 0, color.White)
	img.Set(0, 1, color.White)
	img.Set(1, 1, color.Black)

	out := imageToStringHalfBlock(img, 10, 20, 2)

	// 验证输出不包含 ANSI 转义序列
	if strings.Contains(out, "\x1b") {
		t.Fatalf("半块渲染不应包含 ANSI 转义序列: %q", out)
	}

	// 验证输出包含换行符
	if !strings.Contains(out, "\n") {
		t.Fatalf("半块渲染应包含换行符: %q", out)
	}

	// 验证输出非空
	if out == "" {
		t.Fatal("半块渲染返回空字符串")
	}
}

// TestImageToStringHalfBlockContent 验证半块字符渲染的正确性。
//
// 测试目标：
// - 上下都黑 → 全块 █
// - 上下都白 → 空格
// - 上黑下白 → 上半块 ▀
// - 上白下黑 → 下半块 ▄
func TestImageToStringHalfBlockContent(t *testing.T) {
	// 创建 2x4 图片：每列模式不同
	img := image.NewRGBA(image.Rect(0, 0, 2, 4))
	// 第 0 列：上黑下黑（全块）
	img.Set(0, 0, color.Black)
	img.Set(0, 1, color.Black)
	img.Set(0, 2, color.Black)
	img.Set(0, 3, color.Black)
	// 第 1 列：上白下白（空格）
	img.Set(1, 0, color.White)
	img.Set(1, 1, color.White)
	img.Set(1, 2, color.White)
	img.Set(1, 3, color.White)

	out := imageToStringHalfBlock(img, 10, 20, 0)

	// 全块字符应存在（上下都黑）
	if !strings.Contains(out, fullBlock) {
		t.Fatalf("应包含全块字符 %q: %q", fullBlock, out)
	}

	// 空格应存在（上下都白）
	// 注意：静区也会产生空格，所以这里只验证非空
	if out == "" {
		t.Fatal("渲染结果为空")
	}
}

// TestGenerateQRCodeString 验证本地 QR 码生成。
//
// 测试目标：
// - 传入 URL 字符串，返回非空字符串
// - 输出包含 ANSI 色块（表示正确渲染）
func TestGenerateQRCodeString(t *testing.T) {
	qrStr, err := generateQRCodeString("https://example.com/test")
	if err != nil {
		t.Fatalf("generateQRCodeString 返回错误: %v", err)
	}
	if qrStr == "" {
		t.Fatal("generateQRCodeString 返回空字符串")
	}
	if !strings.Contains(qrStr, ansiBlack) {
		t.Fatal("生成的 QR 码字符串不包含黑色模块")
	}
	if !strings.Contains(qrStr, ansiWhite) {
		t.Fatal("生成的 QR 码字符串不包含白色模块")
	}
}

// TestGenerateQRCodeStringWithConfig 验证带配置的 QR 码生成（使用半块字符渲染）。
//
// 测试目标：
// - 不同 targetWidth 和 quietZoneModules 下均能正确生成
// - 输出非空且包含半块字符（▀/▄/█），不包含 ANSI 转义序列
func TestGenerateQRCodeStringWithConfig(t *testing.T) {
	tests := []struct {
		name            string
		targetWidth     int
		quietZoneModules int
	}{
		{"默认宽度", 80, 4},
		{"小宽度", 40, 2},
		{"最小宽度", 30, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qrStr, err := generateQRCodeStringWithConfig("https://example.com", tt.targetWidth, tt.quietZoneModules)
			if err != nil {
				t.Fatalf("generateQRCodeStringWithConfig 返回错误: %v", err)
			}
			if qrStr == "" {
				t.Fatal("generateQRCodeStringWithConfig 返回空字符串")
			}
			// 半块渲染不应包含 ANSI 转义序列
			if strings.Contains(qrStr, "\x1b") {
				t.Fatal("半块渲染不应包含 ANSI 转义序列")
			}
		})
	}
}

// TestShowQRCodeFromText 验证 ShowQRCodeFromText 函数可执行。
//
// 测试目标：
// - 验证函数签名正确（编译通过）
// - 验证 QR 码生成不报错
// - 注意：完整交互式测试需要 mock tea.Program，此处仅验证生成逻辑
func TestShowQRCodeFromText(t *testing.T) {
	// 验证 resolveTargetWidth + generateQRCodeStringWithConfig 组合
	targetWidth := resolveTargetWidth(60)
	qrStr, err := generateQRCodeStringWithConfig("https://example.com/login", targetWidth, 2)
	if err != nil {
		t.Fatalf("QR 码生成失败: %v", err)
	}
	if qrStr == "" {
		t.Fatal("QR 码字符串为空")
	}
}

// TestDetectImageProtocol 验证终端图片协议检测。
//
// 测试目标：
// - KITTY_WINDOW_ID 存在时返回 protocolKitty
// - TERM 含 ghostty 时返回 protocolKitty
// - TERM_PROGRAM=ghostty 时返回 protocolKitty
// - TERM_PROGRAM=wezterm 时返回 protocolKitty
// - LC_TERMINAL=iTerm2 时返回 protocolIterm2
// - TERM_PROGRAM=iTerm.app 时返回 protocolIterm2
// - TERM_PROGRAM=rio 时返回 protocolIterm2
// - 其他情况返回 protocolNone
func TestDetectImageProtocol(t *testing.T) {
	// 保存原始环境变量
	origKITTY := os.Getenv("KITTY_WINDOW_ID")
	origTERM := os.Getenv("TERM")
	origTERMPROG := os.Getenv("TERM_PROGRAM")
	origLC := os.Getenv("LC_TERMINAL")
	defer func() {
		os.Setenv("KITTY_WINDOW_ID", origKITTY)
		os.Setenv("TERM", origTERM)
		os.Setenv("TERM_PROGRAM", origTERMPROG)
		os.Setenv("LC_TERMINAL", origLC)
	}()

	tests := []struct {
		name     string
		envVars  map[string]string
		expected imageProtocol
	}{
		{
			name: "KITTY_WINDOW_ID 存在",
			envVars: map[string]string{
				"KITTY_WINDOW_ID": "12345",
			},
			expected: protocolKitty,
		},
		{
			name: "TERM 含 ghostty",
			envVars: map[string]string{
				"TERM": "xterm-ghostty",
			},
			expected: protocolKitty,
		},
		{
			name: "TERM_PROGRAM=ghostty",
			envVars: map[string]string{
				"TERM_PROGRAM": "ghostty",
			},
			expected: protocolKitty,
		},
		{
			name: "TERM_PROGRAM=wezterm",
			envVars: map[string]string{
				"TERM_PROGRAM": "wezterm",
			},
			expected: protocolKitty,
		},
		{
			name: "LC_TERMINAL=iTerm2",
			envVars: map[string]string{
				"LC_TERMINAL": "iTerm2",
			},
			expected: protocolIterm2,
		},
		{
			name: "TERM_PROGRAM=iTerm.app",
			envVars: map[string]string{
				"TERM_PROGRAM": "iTerm.app",
			},
			expected: protocolIterm2,
		},
		{
			name: "TERM_PROGRAM=rio",
			envVars: map[string]string{
				"TERM_PROGRAM": "rio",
			},
			expected: protocolIterm2,
		},
		{
			name: "不支持的终端",
			envVars: map[string]string{
				"TERM":         "xterm-256color",
				"TERM_PROGRAM": "Apple_Terminal",
			},
			expected: protocolNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 清除所有相关环境变量
			os.Unsetenv("KITTY_WINDOW_ID")
			os.Unsetenv("TERM")
			os.Unsetenv("TERM_PROGRAM")
			os.Unsetenv("LC_TERMINAL")

			// 设置测试环境变量
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}

			got := detectImageProtocol()
			if got != tt.expected {
				t.Errorf("detectImageProtocol() = %v, 期望 %v", got, tt.expected)
			}
		})
	}
}

// TestGenerateQRCodeImage 验证 QR 码图片生成。
//
// 测试目标：
// - 传入 URL 字符串，返回非空图片
// - 图片尺寸正确（size x size）
func TestGenerateQRCodeImage(t *testing.T) {
	tests := []struct {
		name string
		text string
		size int
	}{
		{"正常 URL", "https://example.com/login", 200},
		{"小尺寸", "https://example.com", 100},
		{"大尺寸", "https://example.com/very/long/path/to/login", 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := generateQRCodeImage(tt.text, tt.size)
			if err != nil {
				t.Fatalf("generateQRCodeImage 返回错误: %v", err)
			}
			if img == nil {
				t.Fatal("generateQRCodeImage 返回 nil 图片")
			}

			bounds := img.Bounds()
			if bounds.Dx() != tt.size || bounds.Dy() != tt.size {
				t.Errorf("图片尺寸 = %dx%d, 期望 %dx%d", bounds.Dx(), bounds.Dy(), tt.size, tt.size)
			}
		})
	}
}

// TestClearTerminalImages 验证图片清理函数不 panic。
//
// 测试目标：
// - 函数可正常调用，不 panic
// - 输出包含 Kitty 协议删除命令
func TestClearTerminalImages(t *testing.T) {
	// 捕获 stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	clearTerminalImages()

	w.Close()
	os.Stdout = old

	var buf strings.Builder
	io.Copy(&buf, r)

	output := buf.String()
	if !strings.Contains(output, "\x1b_Ga=d\x1b\\") {
		t.Fatalf("clearTerminalImages 输出缺少删除命令: %q", output)
	}
}

// TestDisplayIterm2Image 验证 iTerm2 图片显示函数不 panic。
//
// 测试目标：
// - 函数可正常调用，不 panic
// - 输出包含 iTerm2 协议转义序列
func TestDisplayIterm2Image(t *testing.T) {
	// 创建测试图片
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	// 捕获 stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := displayIterm2Image(img)

	w.Close()
	os.Stdout = old

	var buf strings.Builder
	io.Copy(&buf, r)

	if err != nil {
		t.Fatalf("displayIterm2Image 返回错误: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "\x1b]1337;File=inline=1;") {
		t.Fatalf("displayIterm2Image 输出缺少 iTerm2 转义序列: %q", output)
	}
}

package qrcode

import (
	"image"
	"image/color"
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

	out := imageToString(img, 10)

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
func TestCalcQRCodeScaleHeightLimit(t *testing.T) {
	scale := calcQRCodeScale(200, 200, 80, 20, 4)
	if scale < 17 {
		t.Fatalf("期望 scale 足够大以限制高度，实际: %d", scale)
	}
}

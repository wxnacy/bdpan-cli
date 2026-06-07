package handler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/output"
	"github.com/wxnacy/bdpan-cli/pkg/bdtools"
	"github.com/wxnacy/go-bdpan"
)

var fileHandler *FileHandler

// GetFileHandler 返回全局 FileHandler 单例。
// 使用默认 FileService 实现，保持向后兼容。
func GetFileHandler() *FileHandler {
	if fileHandler == nil {
		fileHandler = NewFileHandler(config.GetAccessToken(), &defaultFileService{})
	}
	return fileHandler
}

// NewFileHandler 创建 FileHandler 实例，支持依赖注入。
//
// 参数：
//   - token: 百度网盘 access token
//   - fileSvc: 文件服务接口实现（测试时可注入 mock）
func NewFileHandler(token string, fileSvc FileService) *FileHandler {
	return &FileHandler{
		accessToken: token,
		fileSvc:     fileSvc,
		limit:       1000,
	}
}

type FileHandler struct {
	accessToken string
	fileSvc     FileService
	limit       int32
}

func (h *FileHandler) GetAccessToken() string {
	return h.accessToken
}

func (h *FileHandler) Limit(l int32) *FileHandler {
	h.limit = l
	return h
}

// FormatPath 确保路径以斜杠结尾
func FormatPath(path string) string {
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return path
}

// PrintFileInfo 输出文件详情信息
func PrintFileInfo(file *bdpan.FileInfo) {
	output.Infof("文件详情")
	bdtools.PrintFileInfo(file)
}

// resolveOutputPath 解决文件路径冲突
//
// 如果文件已存在，自动添加数字后缀
// 例如: file.txt -> file(1).txt -> file(2).txt
func (h *FileHandler) resolveOutputPath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}

	// 文件已存在，添加数字后缀
	ext := filepath.Ext(path)
	name := strings.TrimSuffix(path, ext)

	for i := 1; ; i++ {
		newPath := fmt.Sprintf("%s(%d)%s", name, i, ext)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
	}
}

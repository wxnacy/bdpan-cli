// service.go 定义 handler 包的服务接口层。
//
// 通过 FileService 和 AuthService 接口抽象外部 SDK 调用（bdpan、bdtools），
// 使 handler 包可以注入 mock 实现进行单元测试，同时保持生产代码行为不变。
//
// 设计原则（per D-03 接口抽象）：
//   - 接口方法签名与外部 SDK 函数一一对应
//   - defaultFileService/defaultAuthService 委托给原始 SDK 函数
//   - GetFileHandler/GetAuthHandler 保持向后兼容，内部使用 default 实现
package handler

import (
	"github.com/wxnacy/bdpan-cli/internal/api"
	"github.com/wxnacy/bdpan-cli/pkg/bdtools"
	"github.com/wxnacy/go-bdpan"
)

// FileService 封装文件操作的外部 SDK 调用。
//
// FileHandler 通过此接口调用外部依赖，测试时可注入 MockFileService。
type FileService interface {
	// GetFileList 获取文件列表
	GetFileList(token string, req *bdpan.GetFileListReq) (*bdpan.GetFileListRes, error)
	// GetFileByPath 根据路径查找文件
	GetFileByPath(token, path string) (*bdpan.FileInfo, error)
	// DeleteFiles 删除文件
	DeleteFiles(token string, paths ...string) (*bdpan.ManageFileRes, error)
	// MoveFiles 移动文件
	MoveFiles(token, dir string, paths ...string) (*bdpan.ManageFileRes, error)
	// RenameFiles 重命名文件
	RenameFiles(token string, files ...*bdpan.FileManager) (*bdpan.ManageFileRes, error)
	// BatchGetFileInfos 批量获取文件详情
	BatchGetFileInfos(token string, fsids []uint64) ([]*bdpan.FileInfo, error)
	// UploadFile 上传文件
	UploadFile(token, fromPath, toPath string, args ...any) (*bdpan.CreateFileRes, error)
	// GetDirAllFiles 获取目录下所有文件
	GetDirAllFiles(token, dir string) ([]*bdpan.FileInfo, error)
	// GetFileInfo 根据 FSID 获取文件详情
	GetFileInfo(token string, fsid uint64) (*bdpan.FileInfo, error)
	// GetFileContentMD5 获取文件内容 MD5
	GetFileContentMD5(file *bdpan.FileInfo) (string, error)
}

// AuthService 封装认证操作的外部 SDK 调用。
//
// AuthHandler 通过此接口调用外部依赖，测试时可注入 MockAuthService。
type AuthService interface {
	// GetUserInfo 获取用户信息
	GetUserInfo(token string) (*bdpan.GetUserInfoRes, error)
	// GetPanInfo 获取配额信息
	GetPanInfo(token string) (*bdpan.GetPanInfoRes, error)
	// GetDeviceCode 获取设备登录代码
	GetDeviceCode(appKey, scope string) (*bdpan.GetDeviceCodeRes, error)
	// GetDeviceToken 获取设备 Token
	GetDeviceToken(appKey, secretKey, deviceCode string) (*bdpan.GetDeviceTokenRes, error)
}

// defaultFileService 是 FileService 的生产实现，委托给 bdpan/bdtools 包。
type defaultFileService struct{}

func (s *defaultFileService) GetFileList(token string, req *bdpan.GetFileListReq) (*bdpan.GetFileListRes, error) {
	return bdpan.GetFileList(token, req)
}

func (s *defaultFileService) GetFileByPath(token, path string) (*bdpan.FileInfo, error) {
	return bdtools.GetFileByPath(token, path)
}

func (s *defaultFileService) DeleteFiles(token string, paths ...string) (*bdpan.ManageFileRes, error) {
	return bdpan.DeleteFiles(token, paths...)
}

func (s *defaultFileService) MoveFiles(token, dir string, paths ...string) (*bdpan.ManageFileRes, error) {
	return bdpan.MoveFiles(token, dir, paths...)
}

func (s *defaultFileService) RenameFiles(token string, files ...*bdpan.FileManager) (*bdpan.ManageFileRes, error) {
	return bdpan.RenameFiles(token, files...)
}

func (s *defaultFileService) BatchGetFileInfos(token string, fsids []uint64) ([]*bdpan.FileInfo, error) {
	return bdtools.BatchGetFileInfos(token, fsids)
}

func (s *defaultFileService) UploadFile(token, fromPath, toPath string, args ...any) (*bdpan.CreateFileRes, error) {
	return bdtools.UploadFile(token, fromPath, toPath, args...)
}

func (s *defaultFileService) GetDirAllFiles(token, dir string) ([]*bdpan.FileInfo, error) {
	return bdtools.GetDirAllFiles(token, dir)
}

func (s *defaultFileService) GetFileInfo(token string, fsid uint64) (*bdpan.FileInfo, error) {
	return api.GetFileInfo(token, fsid)
}

func (s *defaultFileService) GetFileContentMD5(file *bdpan.FileInfo) (string, error) {
	return bdtools.GetFileContentMD5(file)
}

// defaultAuthService 是 AuthService 的生产实现，委托给 bdpan 包。
type defaultAuthService struct{}

func (s *defaultAuthService) GetUserInfo(token string) (*bdpan.GetUserInfoRes, error) {
	return bdpan.GetUserInfo(token)
}

func (s *defaultAuthService) GetPanInfo(token string) (*bdpan.GetPanInfoRes, error) {
	return bdpan.GetPanInfo(token)
}

func (s *defaultAuthService) GetDeviceCode(appKey, scope string) (*bdpan.GetDeviceCodeRes, error) {
	return bdpan.GetDeviceCode(appKey, scope)
}

func (s *defaultAuthService) GetDeviceToken(appKey, secretKey, deviceCode string) (*bdpan.GetDeviceTokenRes, error) {
	return bdpan.GetDeviceToken(appKey, secretKey, deviceCode)
}

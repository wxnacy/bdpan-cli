// test_helper_test.go 提供 handler 包测试的 mock 实现和辅助函数。
//
// MockFileService 和 MockAuthService 实现 FileService 和 AuthService 接口，
// 使用 testify/mock 框架进行 mock 验证。
package handler

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/wxnacy/bdpan-cli/internal/model"
	"github.com/wxnacy/bdpan-cli/internal/output"
	"github.com/wxnacy/go-bdpan"
)

// MockFileService 是 FileService 接口的 mock 实现。
type MockFileService struct {
	mock.Mock
}

func (m *MockFileService) GetFileList(token string, req *bdpan.GetFileListReq) (*bdpan.GetFileListRes, error) {
	args := m.Called(token, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.GetFileListRes), args.Error(1)
}

func (m *MockFileService) GetFileByPath(token, path string) (*bdpan.FileInfo, error) {
	args := m.Called(token, path)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.FileInfo), args.Error(1)
}

func (m *MockFileService) DeleteFiles(token string, paths ...string) (*bdpan.ManageFileRes, error) {
	// testify/mock 不直接支持 variadic，转换为 []string
	args := m.Called(token, paths)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.ManageFileRes), args.Error(1)
}

func (m *MockFileService) MoveFiles(token, dir string, paths ...string) (*bdpan.ManageFileRes, error) {
	args := m.Called(token, dir, paths)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.ManageFileRes), args.Error(1)
}

func (m *MockFileService) RenameFiles(token string, files ...*bdpan.FileManager) (*bdpan.ManageFileRes, error) {
	args := m.Called(token, files)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.ManageFileRes), args.Error(1)
}

func (m *MockFileService) BatchGetFileInfos(token string, fsids []uint64) ([]*bdpan.FileInfo, error) {
	args := m.Called(token, fsids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*bdpan.FileInfo), args.Error(1)
}

func (m *MockFileService) UploadFile(token, fromPath, toPath string, args2 ...any) (*bdpan.CreateFileRes, error) {
	args := m.Called(token, fromPath, toPath)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.CreateFileRes), args.Error(1)
}

func (m *MockFileService) GetDirAllFiles(token, dir string) ([]*bdpan.FileInfo, error) {
	args := m.Called(token, dir)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*bdpan.FileInfo), args.Error(1)
}

func (m *MockFileService) GetFileInfo(token string, fsid uint64) (*bdpan.FileInfo, error) {
	args := m.Called(token, fsid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.FileInfo), args.Error(1)
}

func (m *MockFileService) GetFileContentMD5(file *bdpan.FileInfo) (string, error) {
	args := m.Called(file)
	return args.String(0), args.Error(1)
}

// MockAuthService 是 AuthService 接口的 mock 实现。
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) GetUserInfo(token string) (*bdpan.GetUserInfoRes, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.GetUserInfoRes), args.Error(1)
}

func (m *MockAuthService) GetPanInfo(token string) (*bdpan.GetPanInfoRes, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.GetPanInfoRes), args.Error(1)
}

func (m *MockAuthService) GetDeviceCode(appKey, scope string) (*bdpan.GetDeviceCodeRes, error) {
	args := m.Called(appKey, scope)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.GetDeviceCodeRes), args.Error(1)
}

func (m *MockAuthService) GetDeviceToken(appKey, secretKey, deviceCode string) (*bdpan.GetDeviceTokenRes, error) {
	args := m.Called(appKey, secretKey, deviceCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bdpan.GetDeviceTokenRes), args.Error(1)
}

// resetHandlerState 重置 handler 包级单例变量。
func resetHandlerState() {
	fileHandler = nil
	authHandler = nil
}

// setupTest 初始化测试环境，每个测试函数开头调用。
//
// 功能：
//   - 重置 handler 包级单例变量
//   - 设置 output 为交互模式（禁用终端输出，避免测试时打印噪音）
//   - 注册 t.Cleanup 恢复状态
func setupTest(t *testing.T) {
	t.Helper()
	resetHandlerState()
	output.SetInteractiveMode(true)
	t.Cleanup(func() {
		output.SetInteractiveMode(false)
		// 重置 Request 单例
		request = nil
		onceRequest = sync.Once{}
	})
}

// setupTestWithDB 初始化测试环境并初始化临时 SQLite 数据库。
//
// 在 setupTest 基础上调用 model.InitTestDB，用于需要数据库交互的测试场景
// （如 GetFilesAndSave、GetFilesFromDBOrReal、refreshFiles、refreshDirSize 等）。
func setupTestWithDB(t *testing.T) {
	t.Helper()
	setupTest(t)
	model.InitTestDB(t)
}

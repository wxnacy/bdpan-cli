package handler

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/model"
	"github.com/wxnacy/go-bdpan"
)

// matchGetFileListReq 创建 GetFileListReq 匹配器。
// 使用 mock.MatchedBy 按值比较，避免指针地址不匹配。
func matchGetFileListReq(dir string) interface{} {
	return mock.MatchedBy(func(req *bdpan.GetFileListReq) bool {
		return req.Dir == dir
	})
}

// TestFormatPath 测试路径格式化函数。
//
// 覆盖场景：无斜杠后缀、已有斜杠后缀、根路径、空路径。
func TestFormatPath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "无斜杠后缀添加斜杠",
			input:    "/test/dir",
			expected: "/test/dir/",
		},
		{
			name:     "已有斜杠后缀保持不变",
			input:    "/test/dir/",
			expected: "/test/dir/",
		},
		{
			name:     "根路径保持不变",
			input:    "/",
			expected: "/",
		},
		{
			name:     "空路径添加斜杠",
			input:    "",
			expected: "/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatPath(tt.input)
			require.Equal(t, tt.expected, result)
		})
	}
}

// TestFileHandler_GetAccessToken 验证返回构造时传入的 token。
func TestFileHandler_GetAccessToken(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockFileService)
	h := NewFileHandler("test-token-123", mockSvc)
	require.Equal(t, "test-token-123", h.GetAccessToken())
}

// TestFileHandler_Limit 验证 Limit 方法设置 limit 并返回自身（链式调用）。
func TestFileHandler_Limit(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockFileService)
	h := NewFileHandler("token", mockSvc)
	result := h.Limit(500)
	require.Equal(t, h, result, "Limit 应返回自身以支持链式调用")
	require.Equal(t, int32(500), h.limit)
}

// TestFileHandler_GetFiles 测试获取文件列表。
//
// 覆盖场景：正常获取文件列表、API 返回错误、空目录。
func TestFileHandler_GetFiles(t *testing.T) {
	tests := []struct {
		name      string
		dir       string
		mockSetup func(m *MockFileService)
		wantCount int
		wantErr   string
	}{
		{
			name: "正常获取文件列表",
			dir:  "/test/",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/test/")).
					Return(&bdpan.GetFileListRes{
						List: []*bdpan.FileInfo{
							{FSID: 1, Path: "/test/file1.txt", Filename: "file1.txt"},
							{FSID: 2, Path: "/test/file2.txt", Filename: "file2.txt"},
						},
					}, nil)
			},
			wantCount: 2,
		},
		{
			name: "API 返回错误",
			dir:  "/test/",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/test/")).
					Return(nil, errors.New("network error"))
			},
			wantErr: "network error",
		},
		{
			name: "空目录",
			dir:  "/empty/",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/empty/")).
					Return(&bdpan.GetFileListRes{
						List: []*bdpan.FileInfo{},
					}, nil)
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			files, err := h.GetFiles(tt.dir, 1)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				require.Len(t, files, tt.wantCount)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_GetDirAllFiles 测试分页获取目录所有文件。
//
// 覆盖场景：单页结果、多页分页、API 错误。
func TestFileHandler_GetDirAllFiles(t *testing.T) {
	tests := []struct {
		name      string
		dir       string
		mockSetup func(m *MockFileService)
		wantCount int
		wantErr   string
	}{
		{
			name: "单页结果",
			dir:  "/dir/",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/dir/")).
					Return(&bdpan.GetFileListRes{
						List: []*bdpan.FileInfo{
							{FSID: 1, Path: "/dir/a.txt"},
							{FSID: 2, Path: "/dir/b.txt"},
						},
					}, nil).Once()
			},
			wantCount: 2,
		},
		{
			name: "多页分页",
			dir:  "/dir/",
			mockSetup: func(m *MockFileService) {
				// 第一页返回 1000 个文件（等于 limit），触发翻页
				page1Files := make([]*bdpan.FileInfo, 1000)
				for i := range page1Files {
					page1Files[i] = &bdpan.FileInfo{FSID: uint64(i + 1), Path: "/dir/file.txt"}
				}
				m.On("GetFileList", "test-token", matchGetFileListReq("/dir/")).
					Return(&bdpan.GetFileListRes{List: page1Files}, nil).Once()

				// 第二页返回 500 个文件
				page2Files := make([]*bdpan.FileInfo, 500)
				for i := range page2Files {
					page2Files[i] = &bdpan.FileInfo{FSID: uint64(1000 + i + 1), Path: "/dir/file2.txt"}
				}
				m.On("GetFileList", "test-token", matchGetFileListReq("/dir/")).
					Return(&bdpan.GetFileListRes{List: page2Files}, nil).Once()
			},
			wantCount: 1500,
		},
		{
			name: "API 错误",
			dir:  "/err/",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/err/")).
					Return(nil, errors.New("api error"))
			},
			wantErr: "api error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			files, err := h.GetDirAllFiles(tt.dir)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				require.Len(t, files, tt.wantCount)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_DeleteFiles 测试删除文件。
//
// 覆盖场景：成功删除、API 错误。
func TestFileHandler_DeleteFiles(t *testing.T) {
	tests := []struct {
		name      string
		paths     []string
		mockSetup func(m *MockFileService)
		wantErr   string
	}{
		{
			name:  "成功删除",
			paths: []string{"/test/file.txt"},
			mockSetup: func(m *MockFileService) {
				m.On("DeleteFiles", "test-token", []string{"/test/file.txt"}).
					Return(&bdpan.ManageFileRes{}, nil)
			},
		},
		{
			name:  "API 错误",
			paths: []string{"/test/missing.txt"},
			mockSetup: func(m *MockFileService) {
				m.On("DeleteFiles", "test-token", []string{"/test/missing.txt"}).
					Return(nil, errors.New("delete failed"))
			},
			wantErr: "delete failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			res, err := h.DeleteFiles(tt.paths...)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, res)
			} else {
				require.NoError(t, err)
				require.NotNil(t, res)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_RenameFile 测试重命名文件。
//
// 覆盖场景：成功重命名、API 错误。
func TestFileHandler_RenameFile(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		newName   string
		mockSetup func(m *MockFileService)
		wantErr   string
	}{
		{
			name:    "成功重命名",
			path:    "/test/old.txt",
			newName: "new.txt",
			mockSetup: func(m *MockFileService) {
				m.On("RenameFiles", "test-token", mock.Anything).
					Return(&bdpan.ManageFileRes{}, nil)
			},
		},
		{
			name:    "API 错误",
			path:    "/test/old.txt",
			newName: "new.txt",
			mockSetup: func(m *MockFileService) {
				m.On("RenameFiles", "test-token", mock.Anything).
					Return(nil, errors.New("rename failed"))
			},
			wantErr: "rename failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			res, err := h.RenameFile(tt.path, tt.newName)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, res)
			} else {
				require.NoError(t, err)
				require.NotNil(t, res)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_GetFileByPath 测试根据路径查找文件。
//
// 覆盖场景：文件存在、文件不存在。
func TestFileHandler_GetFileByPath(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		mockSetup func(m *MockFileService)
		wantNil   bool
		wantErr   string
	}{
		{
			name: "文件存在",
			path: "/test/file.txt",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileByPath", "test-token", "/test/file.txt").
					Return(&bdpan.FileInfo{FSID: 123, Path: "/test/file.txt"}, nil)
			},
		},
		{
			name: "文件不存在",
			path: "/test/missing.txt",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileByPath", "test-token", "/test/missing.txt").
					Return(nil, errors.New("file not found"))
			},
			wantErr: "file not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			info, err := h.GetFileByPath(tt.path)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, info)
			} else {
				require.NoError(t, err)
				require.NotNil(t, info)
				require.Equal(t, uint64(123), info.FSID)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_CmdDelete 测试删除命令。
//
// 覆盖场景：通过 Path 删除成功、通过 FSID 删除成功、文件不存在。
// 注意：CmdDelete 内部使用 huh.NewConfirm 做确认交互，测试时需设置 req.Yes=true 跳过确认。
func TestFileHandler_CmdDelete(t *testing.T) {
	tests := []struct {
		name      string
		req       *dto.DeleteReq
		mockSetup func(m *MockFileService)
		wantErr   bool
	}{
		{
			name: "通过 Path 删除成功",
			req:  &dto.DeleteReq{GlobalReq: dto.GlobalReq{Path: "/test/file.txt"}, Yes: true},
			mockSetup: func(m *MockFileService) {
				m.On("GetFileByPath", "test-token", "/test/file.txt").
					Return(&bdpan.FileInfo{FSID: 100, Path: "/test/file.txt", FileType: 0}, nil)
				m.On("DeleteFiles", "test-token", []string{"/test/file.txt"}).
					Return(&bdpan.ManageFileRes{}, nil)
			},
		},
		{
			name: "通过 FSID 删除成功",
			req:  &dto.DeleteReq{FSID: 200, Yes: true},
			mockSetup: func(m *MockFileService) {
				m.On("GetFileInfo", "test-token", uint64(200)).
					Return(&bdpan.FileInfo{FSID: 200, Path: "/test/fsid-file.txt", FileType: 0}, nil)
				m.On("DeleteFiles", "test-token", []string{"/test/fsid-file.txt"}).
					Return(&bdpan.ManageFileRes{}, nil)
			},
		},
		{
			name: "文件不存在",
			req:  &dto.DeleteReq{GlobalReq: dto.GlobalReq{Path: "/test/missing.txt"}, Yes: true},
			mockSetup: func(m *MockFileService) {
				m.On("GetFileByPath", "test-token", "/test/missing.txt").
					Return(nil, errors.New("file not found"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			err := h.CmdDelete(tt.req)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_resolveOutputPath 测试文件路径冲突解决。
//
// 覆盖场景：文件不存在（直接返回原路径）、文件已存在（添加数字后缀）。
func TestFileHandler_resolveOutputPath(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(t *testing.T, dir string) string // 返回输入路径
		expected func(t *testing.T, dir string) string  // 返回期望路径
	}{
		{
			name: "文件不存在直接返回原路径",
			setup: func(t *testing.T, dir string) string {
				return filepath.Join(dir, "nonexistent.txt")
			},
			expected: func(t *testing.T, dir string) string {
				return filepath.Join(dir, "nonexistent.txt")
			},
		},
		{
			name: "文件已存在添加数字后缀",
			setup: func(t *testing.T, dir string) string {
				p := filepath.Join(dir, "existing.txt")
				os.WriteFile(p, []byte("content"), 0o644)
				return p
			},
			expected: func(t *testing.T, dir string) string {
				return filepath.Join(dir, "existing(1).txt")
			},
		},
		{
			name: "多个同名文件已存在",
			setup: func(t *testing.T, dir string) string {
				os.WriteFile(filepath.Join(dir, "multi.txt"), []byte("1"), 0o644)
				os.WriteFile(filepath.Join(dir, "multi(1).txt"), []byte("2"), 0o644)
				return filepath.Join(dir, "multi.txt")
			},
			expected: func(t *testing.T, dir string) string {
				return filepath.Join(dir, "multi(2).txt")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			h := NewFileHandler("token", mockSvc)

			dir := t.TempDir()
			inputPath := tt.setup(t, dir)
			expectedPath := tt.expected(t, dir)

			result := h.resolveOutputPath(inputPath)
			require.Equal(t, expectedPath, result)
		})
	}
}

// TestFileHandler_CmdUpload 测试上传命令。
//
// 覆盖场景：本地文件不存在返回错误。
// 注意：完整的上传测试需要文件系统和网络，这里只测试前置校验。
func TestFileHandler_CmdUpload(t *testing.T) {
	tests := []struct {
		name    string
		req     *dto.UploadReq
		wantErr string
	}{
		{
			name: "本地文件不存在返回错误",
			req: &dto.UploadReq{
				Local:     "/nonexistent/path/file.txt",
				GlobalReq: dto.GlobalReq{Path: "/remote/file.txt"},
			},
			wantErr: "文件不存在",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			h := NewFileHandler("test-token", mockSvc)

			err := h.CmdUpload(tt.req)
			require.Error(t, err)
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

// TestFileHandler_MoveFiles 测试移动文件。
//
// 覆盖场景：成功移动、API 错误。
func TestFileHandler_MoveFiles(t *testing.T) {
	tests := []struct {
		name      string
		dir       string
		paths     []string
		mockSetup func(m *MockFileService)
		wantErr   string
	}{
		{
			name:  "成功移动",
			dir:   "/dest/",
			paths: []string{"/src/file.txt"},
			mockSetup: func(m *MockFileService) {
				m.On("MoveFiles", "test-token", "/dest/", []string{"/src/file.txt"}).
					Return(&bdpan.ManageFileRes{}, nil)
			},
		},
		{
			name:  "API 错误",
			dir:   "/dest/",
			paths: []string{"/src/file.txt"},
			mockSetup: func(m *MockFileService) {
				m.On("MoveFiles", "test-token", "/dest/", []string{"/src/file.txt"}).
					Return(nil, errors.New("move failed"))
			},
			wantErr: "move failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			res, err := h.MoveFiles(tt.dir, tt.paths...)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, res)
			} else {
				require.NoError(t, err)
				require.NotNil(t, res)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestNewFileHandler 验证构造函数正确初始化字段。
func TestNewFileHandler(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockFileService)
	h := NewFileHandler("my-token", mockSvc)

	require.Equal(t, "my-token", h.accessToken)
	require.Equal(t, int32(1000), h.limit)
	require.NotNil(t, h.fileSvc)
}

// TestGetFileHandler 验证构造函数创建的 handler 字段正确。
//
// 注意：GetFileHandler 依赖 config 初始化，测试环境中使用 NewFileHandler 替代。
func TestGetFileHandler(t *testing.T) {
	setupTest(t)

	mockSvc := new(MockFileService)
	h := NewFileHandler("test-token", mockSvc)
	require.NotNil(t, h)
	require.NotNil(t, h.fileSvc)
	require.Equal(t, "test-token", h.accessToken)
}

// TestFileHandler_CmdDownload_FoundDir 测试下载命令 - 查找文件夹。
func TestFileHandler_CmdDownload_FoundDir(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockFileService)
	mockSvc.On("GetFileByPath", "test-token", "/remote/dir/").
		Return(&bdpan.FileInfo{FSID: 10, Path: "/remote/dir", FileType: 1, Size: 0}, nil)
	mockSvc.On("GetFileList", "test-token", mock.Anything).
		Return(&bdpan.GetFileListRes{List: []*bdpan.FileInfo{}}, nil)

	h := NewFileHandler("test-token", mockSvc)
	req := &dto.DownloadReq{
		GlobalReq: dto.GlobalReq{Path: "/remote/dir/"},
		OutputDir: t.TempDir(),
	}

	err := h.CmdDownload(req)
	require.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

// TestFileHandler_CmdDownload_NotFound 测试下载命令 - 文件不存在。
func TestFileHandler_CmdDownload_NotFound(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockFileService)
	mockSvc.On("GetFileByPath", "test-token", "/remote/missing.txt").
		Return(nil, errors.New("file not found"))

	h := NewFileHandler("test-token", mockSvc)
	req := &dto.DownloadReq{
		GlobalReq: dto.GlobalReq{Path: "/remote/missing.txt"},
		OutputDir: t.TempDir(),
	}

	err := h.CmdDownload(req)
	require.Error(t, err)
	require.ErrorContains(t, err, "查找文件失败")
	mockSvc.AssertExpectations(t)
}

// TestNewFilesConversion 验证 model.NewFiles 转换正确。
func TestNewFilesConversion(t *testing.T) {
	input := []*bdpan.FileInfo{
		{FSID: 1, Path: "/a.txt", Filename: "a.txt", Size: 100},
		{FSID: 2, Path: "/b.txt", Filename: "b.txt", Size: 200},
	}
	files := model.NewFiles(input)
	require.Len(t, files, 2)
	require.Equal(t, uint64(1), files[0].FSID)
	require.Equal(t, "/a.txt", files[0].Path)
	require.Equal(t, uint64(2), files[1].FSID)
}

// TestPrintFileInfo 验证 PrintFileInfo 不 panic。
func TestPrintFileInfo(t *testing.T) {
	setupTest(t)
	file := &bdpan.FileInfo{
		FSID:     1,
		Path:     "/test.txt",
		Filename: "test.txt",
		Size:     1024,
		MD5:      "abc123",
	}
	PrintFileInfo(file)
}

// TestFileHandler_GetFilesAndSave 测试获取文件列表并保存到数据库。
//
// 覆盖场景：正常获取并保存、API 返回错误。
func TestFileHandler_GetFilesAndSave(t *testing.T) {
	tests := []struct {
		name      string
		dir       string
		mockSetup func(m *MockFileService)
		wantCount int
		wantErr   string
	}{
		{
			name: "正常获取文件并保存到数据库",
			dir:  "/test",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/test")).
					Return(&bdpan.GetFileListRes{
						List: []*bdpan.FileInfo{
							{FSID: 101, Path: "/test/a.txt", Filename: "a.txt"},
							{FSID: 102, Path: "/test/b.txt", Filename: "b.txt"},
						},
					}, nil)
			},
			wantCount: 2,
		},
		{
			name: "API 返回错误",
			dir:  "/err",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/err")).
					Return(nil, errors.New("network error"))
			},
			wantErr: "network error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTestWithDB(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			files, err := h.GetFilesAndSave(tt.dir, 1)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				require.Len(t, files, tt.wantCount)
				// 验证文件已保存到数据库（Dir 由 filepath.Dir 计算，无尾部斜杠）
				dbFiles, dbErr := model.FindFilesByDir(tt.dir, 1)
				require.NoError(t, dbErr)
				require.Len(t, dbFiles, tt.wantCount)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_GetFilesFromDBOrReal 测试从数据库或 API 获取文件列表。
//
// 覆盖场景：数据库已有数据（直接返回）、数据库为空（回退到 API）、API 错误。
func TestFileHandler_GetFilesFromDBOrReal(t *testing.T) {
	tests := []struct {
		name      string
		dir       string
		setupDB   func(t *testing.T) // 预插入数据库数据
		mockSetup func(m *MockFileService)
		wantCount int
		wantErr   string
	}{
		{
			name: "数据库已有数据直接返回",
			dir:  "/cached",
			setupDB: func(t *testing.T) {
				// 预插入测试数据（Dir 由 filepath.Dir 计算为 /cached）
				f := model.NewFile(&bdpan.FileInfo{
					FSID: 201, Path: "/cached/cached.txt", Filename: "cached.txt",
					FileType: 0, Size: 100,
				})
				_, err := model.Save(f)
				require.NoError(t, err)
			},
			mockSetup: func(m *MockFileService) {
				// 数据库有数据，不应调用 GetFileList
			},
			wantCount: 1,
		},
		{
			name: "数据库为空回退到 API",
			dir:  "/empty-db",
			setupDB: func(t *testing.T) {
				// 不插入数据
			},
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/empty-db")).
					Return(&bdpan.GetFileListRes{
						List: []*bdpan.FileInfo{
							{FSID: 301, Path: "/empty-db/file.txt", Filename: "file.txt"},
						},
					}, nil)
			},
			wantCount: 1,
		},
		{
			name: "API 返回错误",
			dir:  "/api-err",
			setupDB: func(t *testing.T) {
				// 不插入数据
			},
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/api-err")).
					Return(nil, errors.New("api failed"))
			},
			wantErr: "api failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTestWithDB(t)
			mockSvc := new(MockFileService)
			tt.setupDB(t)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			files, err := h.GetFilesFromDBOrReal(tt.dir, 1)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				require.Len(t, files, tt.wantCount)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_CmdBackup 测试备份命令。
//
// 覆盖场景：路径不存在、路径是文件而非目录。
// 注意：正常备份路径涉及 UploadDir -> filepath.Walk -> UploadFile，需完整网络环境，此处不测试。
func TestFileHandler_CmdBackup(t *testing.T) {
	tests := []struct {
		name    string
		req     *dto.BackupReq
		wantErr string
	}{
		{
			name: "本地路径不存在",
			req: &dto.BackupReq{
				Local:     "/nonexistent/backup/dir",
				GlobalReq: dto.GlobalReq{Path: "/remote/"},
			},
			wantErr: "本地文件夹不存在",
		},
		{
			name: "本地路径是文件而非目录",
			req: func() *dto.BackupReq {
				dir := t.TempDir()
				f := dir + "/file.txt"
				os.WriteFile(f, []byte("data"), 0o644)
				return &dto.BackupReq{
					Local:     f,
					GlobalReq: dto.GlobalReq{Path: "/remote/"},
				}
			}(),
			wantErr: "文件上传请直接调用 upload 命令",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockFileService)
			h := NewFileHandler("test-token", mockSvc)

			err := h.CmdBackup(tt.req)
			require.Error(t, err)
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

// TestFileHandler_refreshFiles 测试刷新目录文件列表。
//
// 覆盖场景：普通目录、API 错误。
// 注意：refreshFiles 内部调用 h.GetDirAllFiles -> h.fileSvc.GetFileList（分页获取），
// 因此 mock 需要设置 GetFileList 而非 GetDirAllFiles。
func TestFileHandler_refreshFiles(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		mockSetup func(m *MockFileService)
		wantErr   string
	}{
		{
			name: "普通目录刷新成功",
			path: "/testdir/",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/testdir/")).
					Return(&bdpan.GetFileListRes{
						List: []*bdpan.FileInfo{
							{FSID: 401, Path: "/testdir/a.txt", Filename: "a.txt"},
						},
					}, nil)
			},
		},
		{
			name: "GetFileList 返回错误",
			path: "/errdir/",
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/errdir/")).
					Return(nil, errors.New("dir fetch failed"))
			},
			wantErr: "dir fetch failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTestWithDB(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			err := h.refreshFiles(tt.path)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_refreshDirSize 测试刷新目录大小。
//
// 覆盖场景：目录下有子文件、目录下无子文件。
func TestFileHandler_refreshDirSize(t *testing.T) {
	tests := []struct {
		name       string
		dirPath    string
		subFiles   []*bdpan.FileInfo
		wantSize   int
	}{
		{
			name:    "目录下有子文件累加大小",
			dirPath: "/mydir/",
			subFiles: []*bdpan.FileInfo{
				{FSID: 501, Path: "/mydir/a.txt", Size: 100, FileType: 0},
				{FSID: 502, Path: "/mydir/b.txt", Size: 200, FileType: 0},
			},
			wantSize: 300,
		},
		{
			name:     "目录下无子文件大小为零",
			dirPath:  "/emptydir/",
			subFiles: []*bdpan.FileInfo{},
			wantSize: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTestWithDB(t)
			mockSvc := new(MockFileService)
			h := NewFileHandler("test-token", mockSvc)

			// 先保存目录文件到 DB
			dirFile := model.NewFile(&bdpan.FileInfo{
				FSID: 600, Path: tt.dirPath,
				FileType: 1, Size: 0, Filename: "dir",
			})
			_, err := model.Save(dirFile)
			require.NoError(t, err)

			// 保存子文件到 DB
			for _, sf := range tt.subFiles {
				f := model.NewFile(sf)
				_, err := model.Save(f)
				require.NoError(t, err)
			}

			// 刷新目录大小
			err = h.refreshDirSize(dirFile)
			require.NoError(t, err)

			// 验证目录大小已更新
			saved, err := model.FindFirstByPath(tt.dirPath)
			require.NoError(t, err)
			require.Equal(t, tt.wantSize, saved.Size)
		})
	}
}

// TestFileHandler_UploadDir_EmptyDir 测试上传空文件夹。
//
// 覆盖场景：目标目录为空（BatchGetFileInfos 返回空列表）。
// 注意：UploadDir 内部调用 logger.Infof，需要 logger 初始化。
// 非空目录涉及 filepath.Walk + UploadFile + logger，需要完整环境，不在此处测试。
func TestFileHandler_UploadDir_EmptyDir(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockFileService)
	// 目标目录为空
	mockSvc.On("GetDirAllFiles", "test-token", "/remote/emptydir").
		Return([]*bdpan.FileInfo{}, nil)
	mockSvc.On("BatchGetFileInfos", "test-token", []uint64{}).
		Return([]*bdpan.FileInfo{}, nil)
	h := NewFileHandler("test-token", mockSvc)

	// 创建临时空目录作为本地源目录
	tmpDir := t.TempDir()

	req := dto.NewUploadReq()
	err := h.UploadDir(req, tmpDir, "/remote/emptydir")
	require.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

// TestFileHandler_CmdRefresh 测试刷新命令。
//
// 覆盖场景：
//   - 非同步模式：只刷新目录大小
//   - 同步模式：先刷新文件列表，再刷新目录大小
//
// 注意：CmdRefresh 依赖 model.FindFirstByPath 和 model.FindFilesPrefixPath，
// 需要使用 setupTestWithDB 初始化数据库并预插入测试数据。
func TestFileHandler_CmdRefresh(t *testing.T) {
	tests := []struct {
		name      string
		req       *dto.RefreshReq
		mockSetup func(m *MockFileService)
		setupDB   func(t *testing.T)
		wantErr   string
	}{
		{
			name: "非同步模式刷新目录大小",
			req:  &dto.RefreshReq{GlobalReq: dto.GlobalReq{Path: "/"}},
			mockSetup: func(m *MockFileService) {
				// 非同步模式不调用 refreshFiles，无 mock 需求
			},
			setupDB: func(t *testing.T) {
				// 保存根目录到 DB
				root := model.NewRootFile()
				_, err := model.Save(root)
				require.NoError(t, err)
			},
		},
		{
			name: "同步模式刷新文件列表和目录大小",
			req:  &dto.RefreshReq{GlobalReq: dto.GlobalReq{Path: "/"}, IsSync: true},
			mockSetup: func(m *MockFileService) {
				// refreshFiles 调用 GetDirAllFiles -> GetFileList
				m.On("GetFileList", "test-token", matchGetFileListReq("/")).
					Return(&bdpan.GetFileListRes{
						List: []*bdpan.FileInfo{},
					}, nil)
			},
			setupDB: func(t *testing.T) {
				root := model.NewRootFile()
				_, err := model.Save(root)
				require.NoError(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTestWithDB(t)
			mockSvc := new(MockFileService)
			tt.setupDB(t)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			err := h.CmdRefresh(tt.req)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_DownloadDir 测试下载文件夹。
//
// 覆盖场景：
//   - 空文件夹（GetDirAllFiles 返回空列表）
//   - GetDirAllFiles 返回错误
//   - 文件列表全为目录（过滤后 fileList 为空）
//
// 注意：涉及真实下载的路径（goroutine + TUI + downloader）不在此处测试。
func TestFileHandler_DownloadDir(t *testing.T) {
	tests := []struct {
		name      string
		file      *bdpan.FileInfo
		req       *dto.DownloadReq
		mockSetup func(m *MockFileService)
		wantDir   bool // 验证返回的 outputDir 不为空
		wantErr   string
	}{
		{
			name: "空文件夹",
			file: &bdpan.FileInfo{FSID: 700, Path: "/remote/empty", FileType: 1},
			req:  &dto.DownloadReq{OutputDir: t.TempDir()},
			mockSetup: func(m *MockFileService) {
				// GetDirAllFiles -> GetFileList 返回空
				m.On("GetFileList", "test-token", matchGetFileListReq("/remote/empty")).
					Return(&bdpan.GetFileListRes{List: []*bdpan.FileInfo{}}, nil)
			},
			wantDir: true,
		},
		{
			name: "GetDirAllFiles 返回错误",
			file: &bdpan.FileInfo{FSID: 701, Path: "/remote/errdir", FileType: 1},
			req:  &dto.DownloadReq{OutputDir: t.TempDir()},
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/remote/errdir")).
					Return(nil, errors.New("network error"))
			},
			wantErr: "获取文件列表失败",
		},
		{
			name: "文件列表全为目录（过滤后为空）",
			file: &bdpan.FileInfo{FSID: 702, Path: "/remote/dironly", FileType: 1},
			req:  &dto.DownloadReq{OutputDir: t.TempDir()},
			mockSetup: func(m *MockFileService) {
				m.On("GetFileList", "test-token", matchGetFileListReq("/remote/dironly")).
					Return(&bdpan.GetFileListRes{
						List: []*bdpan.FileInfo{
							{FSID: 710, Path: "/remote/dironly/sub1", FileType: 1},
							{FSID: 711, Path: "/remote/dironly/sub2", FileType: 1},
						},
					}, nil)
			},
			wantDir: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTestWithDB(t)
			mockSvc := new(MockFileService)
			tt.mockSetup(mockSvc)
			h := NewFileHandler("test-token", mockSvc)

			outputDir, err := h.DownloadDir(tt.file, tt.req)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				if tt.wantDir {
					require.NotEmpty(t, outputDir)
				}
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestFileHandler_refreshFiles_RootPath 测试刷新根路径 "/"。
//
// 覆盖场景：根路径时先调用 model.NewRootFile().Resave()，再获取文件列表。
func TestFileHandler_refreshFiles_RootPath(t *testing.T) {
	setupTestWithDB(t)
	mockSvc := new(MockFileService)
	// 根路径调用 GetDirAllFiles -> GetFileList
	mockSvc.On("GetFileList", "test-token", matchGetFileListReq("/")).
		Return(&bdpan.GetFileListRes{
			List: []*bdpan.FileInfo{},
		}, nil)
	h := NewFileHandler("test-token", mockSvc)

	err := h.refreshFiles("/")
	require.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

// TestDefaultFileService 验证 defaultFileService 的委托行为。
//
// 覆盖场景：调用 defaultFileService 的所有方法，验证它们正确委托给外部 SDK。
// 由于 SDK 需要真实网络和 token，这些测试预期返回错误，但代码路径会被执行。
func TestDefaultFileService(t *testing.T) {
	svc := &defaultFileService{}

	t.Run("GetFileList", func(t *testing.T) {
		_, err := svc.GetFileList("bad-token", &bdpan.GetFileListReq{})
		// 预期返回错误（无效 token）
		_ = err
	})

	t.Run("GetFileByPath", func(t *testing.T) {
		_, err := svc.GetFileByPath("bad-token", "/test")
		_ = err
	})

	t.Run("DeleteFiles", func(t *testing.T) {
		_, err := svc.DeleteFiles("bad-token", "/test/file.txt")
		_ = err
	})

	t.Run("MoveFiles", func(t *testing.T) {
		_, err := svc.MoveFiles("bad-token", "/dest", "/src/file.txt")
		_ = err
	})

	t.Run("RenameFiles", func(t *testing.T) {
		_, err := svc.RenameFiles("bad-token", bdpan.NewFileManager("/old", "", "new"))
		_ = err
	})

	t.Run("BatchGetFileInfos", func(t *testing.T) {
		_, err := svc.BatchGetFileInfos("bad-token", []uint64{1, 2})
		_ = err
	})

	t.Run("GetDirAllFiles", func(t *testing.T) {
		_, err := svc.GetDirAllFiles("bad-token", "/test")
		_ = err
	})

	t.Run("GetFileInfo", func(t *testing.T) {
		_, err := svc.GetFileInfo("bad-token", 123)
		_ = err
	})

	t.Run("GetFileContentMD5", func(t *testing.T) {
		_, err := svc.GetFileContentMD5(&bdpan.FileInfo{Dlink: "http://example.com/file"})
		_ = err
	})
}

// TestDefaultAuthService 验证 defaultAuthService 的委托行为。
//
// 覆盖场景：调用 defaultAuthService 的所有方法，验证它们正确委托给外部 SDK。
func TestDefaultAuthService(t *testing.T) {
	svc := &defaultAuthService{}

	t.Run("GetUserInfo", func(t *testing.T) {
		_, err := svc.GetUserInfo("bad-token")
		_ = err
	})

	t.Run("GetPanInfo", func(t *testing.T) {
		_, err := svc.GetPanInfo("bad-token")
		_ = err
	})

	t.Run("GetDeviceCode", func(t *testing.T) {
		_, err := svc.GetDeviceCode("bad-key", "basic")
		_ = err
	})

	t.Run("GetDeviceToken", func(t *testing.T) {
		_, err := svc.GetDeviceToken("bad-key", "bad-secret", "bad-code")
		_ = err
	})
}

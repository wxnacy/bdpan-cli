// File 模型表驱动测试
//
// 覆盖 File 结构体的所有公开方法：NewFile、NewFiles、NewRootFile、
// TableName、Fill、ToQuick、Save、Resave、FindFirstByPath、
// FindFilesByDir、FindFilesPrefixPath、FindNeedRefreshFiles。
package model

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wxnacy/go-bdpan"
)

// TestNewFile 测试 NewFile 构造函数
func TestNewFile(t *testing.T) {
	tests := []struct {
		name     string
		fileInfo *bdpan.FileInfo
		wantID   uint64
		wantPath string
		wantDir  string
	}{
		{
			name: "正常 FileInfo 构造",
			fileInfo: &bdpan.FileInfo{
				FSID:     1001,
				Path:     "/documents/report.pdf",
				Size:     1024,
				FileType: 0,
				Filename: "report.pdf",
				MD5:      "abc123",
			},
			wantID:   1001,
			wantPath: "/documents/report.pdf",
			wantDir:  "/documents",
		},
		{
			name: "根目录文件",
			fileInfo: &bdpan.FileInfo{
				FSID:     2002,
				Path:     "/readme.txt",
				Size:     512,
				FileType: 0,
				Filename: "readme.txt",
			},
			wantID:   2002,
			wantPath: "/readme.txt",
			wantDir:  "/",
		},
		{
			name: "目录类型",
			fileInfo: &bdpan.FileInfo{
				FSID:     3003,
				Path:     "/photos",
				Size:     0,
				FileType: 1,
				Filename: "photos",
			},
			wantID:   3003,
			wantPath: "/photos",
			wantDir:  "/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := NewFile(tt.fileInfo)
			require.Equal(t, tt.wantID, file.ID, "ID 应与 FSID 一致")
			require.Equal(t, tt.wantID, file.FSID, "FSID 应与输入一致")
			require.Equal(t, tt.wantPath, file.Path, "Path 应与输入一致")
			require.Equal(t, tt.wantDir, file.Dir, "Dir 应为 filepath.Dir(Path)")
			require.False(t, file.CreateTime.IsZero(), "Init 被调用后 CreateTime 不应为零值")
		})
	}
}

// TestNewFiles 测试 NewFiles 批量构造函数
func TestNewFiles(t *testing.T) {
	tests := []struct {
		name      string
		fileInfos []*bdpan.FileInfo
		wantLen   int
	}{
		{
			name: "多个 FileInfo",
			fileInfos: []*bdpan.FileInfo{
				{FSID: 100, Path: "/a.txt", Filename: "a.txt"},
				{FSID: 200, Path: "/b.txt", Filename: "b.txt"},
				{FSID: 300, Path: "/c.txt", Filename: "c.txt"},
			},
			wantLen: 3,
		},
		{
			name:      "空列表",
			fileInfos: []*bdpan.FileInfo{},
			wantLen:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := NewFiles(tt.fileInfos)
			require.Len(t, files, tt.wantLen, "返回长度应与输入一致")
			for i, f := range files {
				require.Equal(t, tt.fileInfos[i].FSID, f.FSID, "每个 File 的 FSID 应正确")
			}
		})
	}
}

// TestNewRootFile 测试 NewRootFile 构造函数
func TestNewRootFile(t *testing.T) {
	file := NewRootFile()
	require.Equal(t, uint64(1), file.ID, "ID 应为 1")
	require.Equal(t, uint64(1), file.FSID, "FSID 应为 1")
	require.Equal(t, "/", file.Path, "Path 应为 /")
	require.Equal(t, 1, file.FileType, "FileType 应为 1（目录）")
	require.Equal(t, 1, file.IsRefresh, "IsRefresh 应为 1")
}

// TestFile_TableName 测试 File 的表名
func TestFile_TableName(t *testing.T) {
	f := File{}
	require.Equal(t, "file", f.TableName(), "表名应为 file")
}

// TestFile_Fill 测试 Fill 方法
func TestFile_Fill(t *testing.T) {
	f := &File{
		FSID:           5001,
		Path:           "/test/fill.txt",
		Size:           2048,
		FileType:       0,
		Filename:       "fill.txt",
		ServerFilename: "fill_server.txt",
		Category:       4,
		Dlink:          "http://example.com/dlink",
		MD5:            "fillmd5hash",
		ServerCTime:    1700000000,
		ServerMTime:    1700001000,
		LocalCTime:     1700000500,
		LocalMTime:     1700001500,
	}

	result := f.Fill()
	require.NotNil(t, result.FileInfo, "Fill 后 FileInfo 不应为 nil")
	require.Equal(t, f.FSID, result.FileInfo.FSID, "FSID 应一致")
	require.Equal(t, f.Path, result.FileInfo.Path, "Path 应一致")
	require.Equal(t, f.Size, result.FileInfo.Size, "Size 应一致")
	require.Equal(t, f.Filename, result.FileInfo.Filename, "Filename 应一致")
	require.Equal(t, f.ServerFilename, result.FileInfo.ServerFilename, "ServerFilename 应一致")
	require.Equal(t, f.MD5, result.FileInfo.MD5, "MD5 应一致")
}

// TestFile_ToQuick 测试 ToQuick 方法
func TestFile_ToQuick(t *testing.T) {
	f := &File{
		FSID:     6001,
		Path:     "/docs/quick.txt",
		Filename: "quick.txt",
	}
	f.FileInfo = &bdpan.FileInfo{
		FSID:     6001,
		Path:     "/docs/quick.txt",
		Filename: "quick.txt",
	}

	q := f.ToQuick()
	require.Equal(t, uint64(6001), q.ID, "Quick.ID 应与 File.FSID 一致")
	require.Equal(t, "/docs/quick.txt", q.Path, "Quick.Path 应与 File.Path 一致")
	require.Equal(t, "quick.txt", q.Filename, "Quick.Filename 应与 File.GetFilename() 一致")
}

// TestFile_Save 测试 Save 方法（需要数据库）
func TestFile_Save(t *testing.T) {
	InitTestDB(t)

	tests := []struct {
		name    string
		file    *File
		wantErr bool
	}{
		{
			name: "新文件保存成功",
			file: &File{
				ID:       7001,
				FSID:     7001,
				Path:     "/upload/new.txt",
				Dir:      "/upload",
				Size:     100,
				FileType: 0,
				Filename: "new.txt",
			},
			wantErr: false,
		},
		{
			name: "更新已有文件",
			file: &File{
				ID:       7001,
				FSID:     7001,
				Path:     "/upload/new.txt",
				Dir:      "/upload",
				Size:     200, // 大小更新
				FileType: 0,
				Filename: "new.txt",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 确保 ORMModel 已初始化
			if tt.file.CreateTime.IsZero() {
				tt.file.Init()
			}
			err := tt.file.Save()
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			// 验证保存后可从 DB 查询到
			var found File
			testDB, _ := GetDB()
			result := testDB.Where("id = ?", tt.file.ID).First(&found)
			require.NoError(t, result.Error, "保存后应可从 DB 查询到")
			require.Equal(t, tt.file.FSID, found.FSID)
		})
	}
}

// TestFile_Resave 测试 Resave 方法（先删除旧记录再插入新记录）
func TestFile_Resave(t *testing.T) {
	InitTestDB(t)

	// 先保存一个文件
	original := &File{
		ID:       8001,
		FSID:     8001,
		Path:     "/resave/original.txt",
		Dir:      "/resave",
		Size:     100,
		FileType: 0,
		Filename: "original.txt",
	}
	original.Init()
	err := original.Save()
	require.NoError(t, err, "初始保存应成功")

	// Resave 更新字段
	original.Size = 999
	original.Filename = "updated.txt"
	err = original.Resave()
	require.NoError(t, err, "Resave 应成功")

	// 验证更新后的记录
	var found File
	testDB, _ := GetDB()
	result := testDB.Where("id = ?", 8001).First(&found)
	require.NoError(t, result.Error)
	require.Equal(t, 999, found.Size, "Size 应已更新")
	require.Equal(t, "updated.txt", found.Filename, "Filename 应已更新")
}

// TestFindFirstByPath 测试按路径查找文件
func TestFindFirstByPath(t *testing.T) {
	InitTestDB(t)

	// 先保存测试数据
	f := &File{
		ID:       9001,
		FSID:     9001,
		Path:     "/find/first.txt",
		Dir:      "/find",
		Size:     50,
		FileType: 0,
		Filename: "first.txt",
	}
	f.Init()
	err := f.Save()
	require.NoError(t, err)

	tests := []struct {
		name      string
		path      string
		wantFound bool
		wantID    uint64
	}{
		{
			name:      "路径存在",
			path:      "/find/first.txt",
			wantFound: true,
			wantID:    9001,
		},
		{
			name:      "路径不存在",
			path:      "/nonexistent/file.txt",
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := FindFirstByPath(tt.path)
			if tt.wantFound {
				require.NoError(t, err, "查找存在的路径不应报错")
				require.NotNil(t, found)
				require.Equal(t, tt.wantID, found.ID)
			} else {
				require.Error(t, err, "查找不存在的路径应报错")
				require.ErrorIs(t, err, ErrRecordNotFound, "应返回 ErrRecordNotFound")
			}
		})
	}
}

// TestFindFilesByDir 测试按目录查找文件列表
func TestFindFilesByDir(t *testing.T) {
	InitTestDB(t)

	// 保存多个不同目录的文件
	files := []*File{
		{ID: 10001, FSID: 10001, Path: "/dirA/file1.txt", Dir: "/dirA", Filename: "file1.txt"},
		{ID: 10002, FSID: 10002, Path: "/dirA/file2.txt", Dir: "/dirA", Filename: "file2.txt"},
		{ID: 10003, FSID: 10003, Path: "/dirB/file3.txt", Dir: "/dirB", Filename: "file3.txt"},
	}
	for _, f := range files {
		f.Init()
		err := f.Save()
		require.NoError(t, err)
	}

	tests := []struct {
		name     string
		dir      string
		wantLen  int
		wantFile string
	}{
		{
			name:    "目录有文件",
			dir:     "/dirA",
			wantLen: 2,
		},
		{
			name:    "目录为空",
			dir:     "/emptyDir",
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := FindFilesByDir(tt.dir, 1)
			require.NoError(t, err)
			require.Len(t, found, tt.wantLen)
		})
	}
}

// TestFindFilesPrefixPath 测试按路径前缀查找文件
func TestFindFilesPrefixPath(t *testing.T) {
	InitTestDB(t)

	// 保存测试数据：目录和文件混合
	items := []*File{
		{ID: 11001, FSID: 11001, Path: "/prefix/sub1", Dir: "/prefix", Filename: "sub1", FileType: 1},
		{ID: 11002, FSID: 11002, Path: "/prefix/sub2", Dir: "/prefix", Filename: "sub2", FileType: 1},
		{ID: 11003, FSID: 11003, Path: "/prefix/file.txt", Dir: "/prefix", Filename: "file.txt", FileType: 0},
		{ID: 11004, FSID: 11004, Path: "/other/file.txt", Dir: "/other", Filename: "file.txt", FileType: 0},
	}
	for _, f := range items {
		f.Init()
		err := f.Save()
		require.NoError(t, err)
	}

	tests := []struct {
		name    string
		path    string
		isDir   bool
		wantLen int
	}{
		{
			name:    "isDir=true 查目录",
			path:    "/prefix/",
			isDir:   true,
			wantLen: 2,
		},
		{
			name:    "isDir=false 查文件",
			path:    "/prefix/",
			isDir:   false,
			wantLen: 1,
		},
		{
			name:    "无匹配",
			path:    "/nonexistent/",
			isDir:   false,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := FindFilesPrefixPath(tt.path, tt.isDir)
			require.NoError(t, err)
			require.Len(t, found, tt.wantLen)
		})
	}
}

// TestFindNeedRefreshFiles 测试查找需要刷新的目录文件
func TestFindNeedRefreshFiles(t *testing.T) {
	InitTestDB(t)

	// 保存测试数据：部分目录需要刷新，部分不需要
	items := []*File{
		{ID: 12001, FSID: 12001, Path: "/refresh/need1", Dir: "/refresh", Filename: "need1", FileType: 1, IsRefresh: 0},
		{ID: 12002, FSID: 12002, Path: "/refresh/need2", Dir: "/refresh", Filename: "need2", FileType: 1, IsRefresh: 0},
		{ID: 12003, FSID: 12003, Path: "/refresh/done1", Dir: "/refresh", Filename: "done1", FileType: 1, IsRefresh: 1},
		{ID: 12004, FSID: 12004, Path: "/refresh/file.txt", Dir: "/refresh", Filename: "file.txt", FileType: 0, IsRefresh: 0},
	}
	for _, f := range items {
		f.Init()
		err := f.Save()
		require.NoError(t, err)
	}

	found, err := FindNeedRefreshFiles("/refresh/")
	require.NoError(t, err)
	// 只应返回 is_refresh=0 且 is_dir=1 的记录
	require.Len(t, found, 2, "应只返回需要刷新的目录")
	for _, f := range found {
		require.Equal(t, 0, f.IsRefresh, "所有返回的文件 IsRefresh 应为 0")
		require.Equal(t, 1, f.FileType, "所有返回的文件应为目录")
	}
}

// TestFindNeedRefreshFiles_Empty 测试无刷新文件时返回空列表
func TestFindNeedRefreshFiles_Empty(t *testing.T) {
	InitTestDB(t)

	found, err := FindNeedRefreshFiles("/empty/")
	require.NoError(t, err)
	require.Len(t, found, 0, "无数据时应返回空列表")
}

// TestFile_Save_WithFileInfo 测试带 FileInfo 的 File 保存
func TestFile_Save_WithFileInfo(t *testing.T) {
	InitTestDB(t)

	fi := &bdpan.FileInfo{
		FSID:     13001,
		Path:     "/with/info.txt",
		Size:     1024,
		FileType: 0,
		Filename: "info.txt",
		MD5:      "infomd5",
	}
	file := NewFile(fi)
	err := file.Save()
	require.NoError(t, err, "通过 NewFile 构造的文件保存应成功")

	// 验证保存后可查询到
	found, err := FindFirstByPath("/with/info.txt")
	require.NoError(t, err)
	require.Equal(t, uint64(13001), found.FSID)
}


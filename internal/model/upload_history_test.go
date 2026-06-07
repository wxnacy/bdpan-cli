// UploadHistory 模型表驱动测试
//
// 覆盖 UploadHistory 结构体的 TableName 和 FindUploadHistoryByLocalMD5 方法。
package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestUploadHistory_TableName 测试表名
func TestUploadHistory_TableName(t *testing.T) {
	uh := UploadHistory{}
	require.Equal(t, "upload_history", uh.TableName(), "表名应为 upload_history")
}

// TestFindUploadHistoryByLocalMD5 测试按本地 MD5 查找上传历史
func TestFindUploadHistoryByLocalMD5(t *testing.T) {
	InitTestDB(t)

	// 保存测试数据
	record := &UploadHistory{
		FSID:           20001,
		Path:           "/uploaded/file.txt",
		Size:           512,
		ServerFilename: "file.txt",
		Category:       4,
		MD5:            "servermd5",
		LocalMD5:       "localmd5abc",
	}
	record.Init()
	testDB, _ := GetDB()
	err := testDB.Save(record).Error
	require.NoError(t, err, "保存测试数据应成功")

	tests := []struct {
		name      string
		md5       string
		wantFound bool
		wantFSID  uint64
	}{
		{
			name:      "MD5 存在",
			md5:       "localmd5abc",
			wantFound: true,
			wantFSID:  20001,
		},
		{
			name:      "MD5 不存在",
			md5:       "nonexistentmd5",
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := FindUploadHistoryByLocalMD5(tt.md5)
			if tt.wantFound {
				require.NoError(t, err, "查找存在的 MD5 不应报错")
				require.NotNil(t, found)
				require.Equal(t, tt.wantFSID, found.FSID)
			} else {
				require.Error(t, err, "查找不存在的 MD5 应报错")
				require.ErrorIs(t, err, ErrRecordNotFound, "应返回 ErrRecordNotFound")
			}
		})
	}
}

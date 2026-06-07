package model

import "fmt"

type UploadHistory struct {
	FSID           uint64 `json:"fs_id" gorm:"primaryKey;column:fs_id"`
	Path           string `json:"path"`
	Size           uint64 `json:"size"`
	ServerFilename string `json:"server_filename"`
	Category       int32  `json:"category"`
	MD5            string `json:"md5"`
	LocalMD5       string `json:"local_md5"`
	CTime          uint64 `json:"ctime"`
	MTime          uint64 `json:"mtime"`
	ORMModel
}

func (UploadHistory) TableName() string {
	return "upload_history"
}

// FindUploadHistoryByLocalMD5 根据本地 MD5 查找上传历史记录
//
// 返回 (*UploadHistory, error)，调用方需检查 error 后再使用返回的记录。
// 如果记录不存在，返回 nil 和 ErrRecordNotFound。
func FindUploadHistoryByLocalMD5(md5 string) (*UploadHistory, error) {
	var m UploadHistory
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	if err := db.Where(
		"local_md5 = ?",
		md5,
	).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

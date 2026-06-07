package model

import (
	"fmt"
	"path/filepath"
	"reflect"

	"github.com/wxnacy/go-bdpan"
)

func NewRootFile() *File {
	file := File{
		ID:        1,
		FSID:      1,
		Path:      "/",
		FileType:  1,
		IsRefresh: 1,
	}
	return &file
}

func NewFiles(files []*bdpan.FileInfo) []*File {
	res := make([]*File, 0)
	for _, f := range files {
		res = append(res, NewFile(f))
	}
	return res
}

func NewFile(f *bdpan.FileInfo) *File {
	file := File{
		FileInfo:       f,
		ID:             f.FSID,
		FSID:           f.FSID,
		Path:           f.Path,
		Dir:            filepath.Dir(f.Path),
		Size:           f.Size,
		FileType:       f.FileType,
		Filename:       f.Filename,
		ServerFilename: f.ServerFilename,
		Category:       f.Category,
		Dlink:          f.Dlink,
		MD5:            f.MD5,
		ServerCTime:    f.ServerCTime,
		ServerMTime:    f.ServerMTime,
		LocalCTime:     f.LocalCTime,
		LocalMTime:     f.LocalMTime,
		// Thumbs:         fileInfoDto.Thumbs,
	}
	file.Init()
	return &file
}

// 生成 sqlite3 建表语句,开头加上删除语句
// sqlite3 字段要符合 gorm 命名规则
type File struct {
	*bdpan.FileInfo `gorm:"-"`
	ID              uint64 `gorm:"primaryKey;"`
	FSID            uint64 `json:"fs_id" gorm:"column:fs_id"`
	Path            string `json:"path"`
	Dir             string `json:"dir"`
	Size            int    `json:"size"`
	FileType        int    `json:"isdir" gorm:"column:is_dir"`
	Filename        string `json:"filename"`
	ServerFilename  string `json:"server_filename"`
	Category        int    `json:"category"`
	Dlink           string `json:"dlink"`
	MD5             string `json:"md5"`
	ServerCTime     int64  `json:"server_ctime"`
	ServerMTime     int64  `json:"server_mtime"`
	LocalCTime      int64  `json:"local_ctime"`
	LocalMTime      int64  `json:"local_mtime"`

	// custom
	IsRefresh int  `json:"is_refresh"`
	Level     int  `json:"level"`
	IsSelect  bool `gorm:"-" json:"is_select"` // 是否选中，tui 表格使用
	ORMModel
}

func (File) TableName() string {
	return "file"
}

func (f *File) Fill() *File {
	f.FileInfo = &bdpan.FileInfo{
		FSID:           f.FSID,
		Path:           f.Path,
		Size:           f.Size,
		FileType:       f.FileType,
		Filename:       f.Filename,
		ServerFilename: f.ServerFilename,
		Category:       f.Category,
		Dlink:          f.Dlink,
		MD5:            f.MD5,
		ServerCTime:    f.ServerCTime,
		ServerMTime:    f.ServerMTime,
		LocalCTime:     f.LocalCTime,
		LocalMTime:     f.LocalMTime,
	}
	return f
}

func (f *File) ToQuick() *Quick {
	q := &Quick{
		ID:       f.FSID,
		Filename: f.GetFilename(),
		Path:     f.Path,
	}
	q.Init()
	return q
}

// Save 保存文件到数据库
//
// 返回 error，调用方需检查 error 确认保存成功。
func (f *File) Save() error {
	db, err := GetDB()
	if err != nil {
		return fmt.Errorf("获取数据库失败: %w", err)
	}
	return db.Save(f).Error
}

// Resave 重新保存文件（先删除旧记录再插入新记录）
//
// 返回 error，调用方需检查 error 确认操作成功。
func (f *File) Resave() error {
	db, err := GetDB()
	if err != nil {
		return fmt.Errorf("获取数据库失败: %w", err)
	}
	if err := db.Where("id = ?", f.ID).Delete(f).Error; err != nil {
		return fmt.Errorf("删除旧记录失败: %w", err)
	}
	return f.Save()
}

// FindNeedRefreshFiles 查找需要刷新的目录文件
//
// 返回 ([]*File, error)，调用方需检查 error 后再使用返回的列表。
func FindNeedRefreshFiles(path string) ([]*File, error) {
	var files []*File
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	if err := db.Where("is_refresh = 0 and is_dir = 1 and path like ?", fmt.Sprintf("%s%%", path)).Find(&files).Error; err != nil {
		return nil, err
	}
	for _, v := range files {
		v.Fill()
	}
	return files, nil
}

// func FindFirstByID(id uint64) *File {
// var file *File
// GetDB().Where("id = ?", id).First(&file)
// return file.Fill()
// }

// FindFirstByPath 根据路径查找第一个文件
//
// 返回 (*File, error)，调用方需检查 error 后再使用返回的文件。
func FindFirstByPath(path string) (*File, error) {
	var file *File
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	if err := db.Where("path = ?", path).First(&file).Error; err != nil {
		return nil, err
	}
	return file.Fill(), nil
}

// FindFilesByDir 根据目录路径查找文件列表
//
// 返回 ([]*File, error)，调用方需检查 error 后再使用返回的列表。
func FindFilesByDir(dir string, page int) ([]*File, error) {
	var files []*File
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	if err := db.Where(
		"dir = ?",
		dir,
	).Find(&files).Error; err != nil {
		return nil, err
	}
	for _, v := range files {
		v.Fill()
	}
	return files, nil
}

// FindFilesPrefixPath 根据路径前缀查找文件列表
//
// 返回 ([]*File, error)，调用方需检查 error 后再使用返回的列表。
func FindFilesPrefixPath(path string, isDir bool) ([]*File, error) {
	var files []*File
	d := 0
	if isDir {
		d = 1
	}
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	if err := db.Where(
		"path like ? and is_dir = ?",
		fmt.Sprintf("%s%%", path),
		d,
	).Find(&files).Error; err != nil {
		return nil, err
	}
	for _, v := range files {
		v.Fill()
	}
	return files, nil
}

func copyFields(dst, src interface{}) {
	dstVal := reflect.ValueOf(dst).Elem()
	srcVal := reflect.ValueOf(src)

	for i := 0; i < dstVal.NumField(); i++ {
		srcField := srcVal.Type().Field(i)
		dstField := dstVal.FieldByName(srcField.Name)
		if dstField.IsValid() && dstField.CanSet() {
			dstField.Set(srcVal.Field(i))
		}
	}
}

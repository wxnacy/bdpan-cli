// test_helper.go 提供测试专用的数据库初始化函数。
// 该文件是导出的（非 _test.go），供 model 包内部测试和 taskstore 等跨包测试使用。
package model

import (
	"path/filepath"
	"sync"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitTestDB 初始化测试专用数据库，使用 t.TempDir() 创建临时 SQLite 文件。
// 该函数是导出的，供 model 包内部测试和 taskstore 等跨包测试使用。
// 测试结束后通过 t.Cleanup 自动重置全局 DB 状态。
func InitTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	// 重置全局状态，确保每个测试使用独立的数据库
	db = nil
	dbErr = nil
	once1 = sync.Once{}

	dir := t.TempDir()
	dsn := filepath.Join(dir, "test.db") +
		"?_journal_mode=wal&_synchronous=normal&_busy_timeout=5000" +
		"&_foreign_keys=on&mode=rwc&check_same_thread=false"

	var err error
	db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}

	// 自动迁移所有表结构
	if err := db.AutoMigrate(&UploadHistory{}, &File{}, &Quick{}, &Task{}, &TaskChild{}); err != nil {
		t.Fatalf("测试数据库迁移失败: %v", err)
	}

	// 测试结束后自动重置全局状态
	t.Cleanup(func() {
		db = nil
		dbErr = nil
		once1 = sync.Once{}
	})

	return db
}

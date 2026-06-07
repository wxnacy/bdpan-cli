package model

import (
	"fmt"

	"gorm.io/gorm"
)

// Save 保存数据到数据库
//
// 返回 (*gorm.DB, error)，调用方需检查 error 后再使用返回的 *gorm.DB。
func Save(value interface{}) (*gorm.DB, error) {
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	return db.Save(value), nil
}

// DeleteById 根据 ID 软删除记录（设置 is_delete=1）
//
// 返回 (*gorm.DB, error)，调用方需检查 error 后再使用返回的 *gorm.DB。
func DeleteById[T any](id int) (*gorm.DB, error) {
	var v T
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	return db.Model(&v).Where("id = ?", id).Update("is_delete", 1), nil
}

// FindFirstByID 根据 ID 查找第一条记录
//
// 返回 (*T, error)，调用方需检查 error 后再使用返回的记录。
func FindFirstByID[T any](id int) (*T, error) {
	var v T
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	if err := db.Where("id = ?", id).First(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

// FindItems 查找所有未删除的记录
//
// 返回 ([]*T, error)，调用方需检查 error 后再使用返回的列表。
func FindItems[T any]() ([]*T, error) {
	var v []*T
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库失败: %w", err)
	}
	if err := db.Where("is_delete = 0").Order("create_time").Find(&v).Error; err != nil {
		return nil, err
	}
	return v, nil
}

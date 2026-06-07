// 泛型方法表驱动测试
//
// 覆盖 method.go 中的泛型方法：Save、DeleteById、FindFirstByID、FindItems，
// 以及 ORMModel 的 Init 和 IsNil 方法。
package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestSave 测试泛型 Save 方法
func TestSave(t *testing.T) {
	InitTestDB(t)

	tests := []struct {
		name    string
		value   interface{}
		wantErr bool
	}{
		{
			name: "保存 File 成功",
			value: &File{
				ID:       30001,
				FSID:     30001,
				Path:     "/save/file.txt",
				Dir:      "/save",
				Size:     100,
				FileType: 0,
				Filename: "file.txt",
				ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()},
			},
			wantErr: false,
		},
		{
			name: "保存 Quick 成功",
			value: &Quick{
				ID:       30002,
				Filename: "quick.txt",
				Path:     "/save/quick.txt",
				Key:      "sq1",
				ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()},
			},
			wantErr: false,
		},
		{
			name: "更新已有记录（相同主键）",
			value: &File{
				ID:       30001,
				FSID:     30001,
				Path:     "/save/file.txt",
				Dir:      "/save",
				Size:     999, // 更新大小
				FileType: 0,
				Filename: "file.txt",
				ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Save(tt.value)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err, "保存不应报错")
			require.NoError(t, result.Error, "返回的 *gorm.DB 不应有 Error")

			// 验证保存后可通过 GetDB 查询确认记录存在
			testDB, _ := GetDB()
			switch v := tt.value.(type) {
			case *File:
				var found File
				r := testDB.Where("id = ?", v.ID).First(&found)
				require.NoError(t, r.Error, "保存后应可查询到 File")
			case *Quick:
				var found Quick
				r := testDB.Where("id = ?", v.ID).First(&found)
				require.NoError(t, r.Error, "保存后应可查询到 Quick")
			}
		})
	}
}

// TestDeleteById 测试泛型 DeleteById 方法（软删除）
func TestDeleteById(t *testing.T) {
	InitTestDB(t)

	// 先保存测试数据
	f := &File{
		ID:       40001,
		FSID:     40001,
		Path:     "/delete/file.txt",
		Dir:      "/delete",
		Size:     100,
		FileType: 0,
		Filename: "file.txt",
		ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()},
	}
	_, err := Save(f)
	require.NoError(t, err)

	// 保存另一个文件，用于验证删除不影响其他记录
	f2 := &File{
		ID:       40002,
		FSID:     40002,
		Path:     "/delete/other.txt",
		Dir:      "/delete",
		Size:     200,
		FileType: 0,
		Filename: "other.txt",
		ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()},
	}
	_, err = Save(f2)
	require.NoError(t, err)

	tests := []struct {
		name       string
		id         int
		wantDelete bool
	}{
		{
			name:       "删除存在的 File",
			id:         40001,
			wantDelete: true,
		},
		{
			name:       "删除不存在的 ID",
			id:         99999,
			wantDelete: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DeleteById[File](tt.id)
			require.NoError(t, err, "DeleteById 不应返回 error")

			testDB, _ := GetDB()
			if tt.wantDelete {
				// 验证 is_delete 字段被设为 1
				var found File
				testDB.Where("id = ?", tt.id).First(&found)
				require.Equal(t, int8(1), found.IsDelete, "is_delete 应为 1")
			}

			// 验证其他记录不受影响
			var other File
			r := testDB.Where("id = ?", 40002).First(&other)
			require.NoError(t, r.Error, "其他记录不应受影响")
			require.Equal(t, int8(0), other.IsDelete, "其他记录的 is_delete 应为 0")
		})
	}
}

// TestFindFirstByID 测试泛型 FindFirstByID 方法
func TestFindFirstByID(t *testing.T) {
	InitTestDB(t)

	// 保存测试数据
	f := &File{
		ID:       50001,
		FSID:     50001,
		Path:     "/findbyid/file.txt",
		Dir:      "/findbyid",
		Size:     100,
		FileType: 0,
		Filename: "file.txt",
		ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()},
	}
	_, err := Save(f)
	require.NoError(t, err)

	q := &Quick{
		ID:       50002,
		Filename: "quick.txt",
		Path:     "/findbyid/quick.txt",
		Key:      "fq1",
		ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()},
	}
	_, err = Save(q)
	require.NoError(t, err)

	tests := []struct {
		name      string
		id        int
		wantFound bool
	}{
		{
			name:      "ID 存在（File）",
			id:        50001,
			wantFound: true,
		},
		{
			name:      "ID 不存在",
			id:        88888,
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := FindFirstByID[File](tt.id)
			if tt.wantFound {
				require.NoError(t, err, "查找存在的 ID 不应报错")
				require.NotNil(t, found)
				require.Equal(t, uint64(tt.id), found.ID)
			} else {
				require.Error(t, err, "查找不存在的 ID 应报错")
				require.ErrorIs(t, err, ErrRecordNotFound, "应返回 ErrRecordNotFound")
			}
		})
	}

	// 额外测试：泛型支持 Quick 模型
	t.Run("ID 存在（Quick）", func(t *testing.T) {
		found, err := FindFirstByID[Quick](50002)
		require.NoError(t, err)
		require.NotNil(t, found)
		require.Equal(t, uint64(50002), found.ID)
	})
}

// TestFindItems 测试泛型 FindItems 方法（只返回未删除的记录）
func TestFindItems(t *testing.T) {
	InitTestDB(t)

	// 保存多条记录，部分设置 is_delete=1
	items := []*File{
		{ID: 60001, FSID: 60001, Path: "/items/a.txt", Dir: "/items", Filename: "a.txt", ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()}},
		{ID: 60002, FSID: 60002, Path: "/items/b.txt", Dir: "/items", Filename: "b.txt", ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()}},
		{ID: 60003, FSID: 60003, Path: "/items/c.txt", Dir: "/items", Filename: "c.txt", ORMModel: ORMModel{CreateTime: time.Now(), UpdateTime: time.Now()}},
	}
	for _, item := range items {
		_, err := Save(item)
		require.NoError(t, err)
	}

	// 软删除部分记录
	_, err := DeleteById[File](60002)
	require.NoError(t, err)

	t.Run("混合删除状态：只返回未删除的", func(t *testing.T) {
		found, err := FindItems[File]()
		require.NoError(t, err)
		require.Len(t, found, 2, "应只返回 2 条未删除的记录")
		for _, f := range found {
			require.NotEqual(t, uint64(60002), f.ID, "不应包含已删除的记录")
		}
	})

	t.Run("全部已删除：返回空列表", func(t *testing.T) {
		// 删除剩余记录
		_, err := DeleteById[File](60001)
		require.NoError(t, err)
		_, err = DeleteById[File](60003)
		require.NoError(t, err)

		found, err := FindItems[File]()
		require.NoError(t, err)
		require.Len(t, found, 0, "全部删除后应返回空列表")
	})
}

// TestORMModel_Init 测试 ORMModel 的 Init 方法
func TestORMModel_Init(t *testing.T) {
	o := &ORMModel{}
	require.True(t, o.IsNil(), "零值 ORMModel 的 IsNil 应返回 true")

	o.Init()
	require.False(t, o.CreateTime.IsZero(), "Init 后 CreateTime 不应为零值")
	require.False(t, o.UpdateTime.IsZero(), "Init 后 UpdateTime 不应为零值")
}

// TestORMModel_IsNil 测试 ORMModel 的 IsNil 方法
func TestORMModel_IsNil(t *testing.T) {
	tests := []struct {
		name   string
		model  ORMModel
		expect bool
	}{
		{
			name:   "零值 ORMModel 返回 true",
			model:  ORMModel{},
			expect: true,
		},
		{
			name:   "Init 后返回 false",
			model:  func() ORMModel { m := ORMModel{}; m.Init(); return m }(),
			expect: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expect, tt.model.IsNil())
		})
	}
}

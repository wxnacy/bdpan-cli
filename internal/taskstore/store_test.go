// store_test.go 为 taskstore 包提供全面的表驱动单元测试。
// 覆盖所有公开函数：BuildIdentitySHA1、ClaimOrCreate、Heartbeat、Get、
// ListRunning、Cancel、Complete、Fail、SetCanceled，以及未导出的 isAlive。
//
// 测试使用 model.InitTestDB(t) 初始化临时 SQLite 数据库，确保测试隔离。
package taskstore

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wxnacy/bdpan-cli/internal/model"
)

// TestMain 用于全局设置（如需要）。
func TestMain(m *testing.M) {
	m.Run()
}

// ---------------------------------------------------------------------------
// BuildIdentitySHA1 测试
// ---------------------------------------------------------------------------

func TestBuildIdentitySHA1(t *testing.T) {
	tests := []struct {
		name   string
		parts  []string
		check  func(t *testing.T, result string)
	}{
		{
			name:  "幂等性-相同输入产生相同hash",
			parts: []string{"download", "/path/to/file", "/output"},
			check: func(t *testing.T, result string) {
				second := BuildIdentitySHA1("download", "/path/to/file", "/output")
				require.Equal(t, result, second, "相同输入应产生相同 hash")
			},
		},
		{
			name:  "不同输入产生不同hash",
			parts: []string{"download", "/path/a"},
			check: func(t *testing.T, result string) {
				other := BuildIdentitySHA1("download", "/path/b")
				require.NotEqual(t, result, other, "不同输入应产生不同 hash")
			},
		},
		{
			name:  "空输入",
			parts: []string{},
			check: func(t *testing.T, result string) {
				require.Len(t, result, 40, "SHA1 应返回 40 字符十六进制字符串")
			},
		},
		{
			name:  "单个参数",
			parts: []string{"single"},
			check: func(t *testing.T, result string) {
				require.Len(t, result, 40, "SHA1 应返回 40 字符十六进制字符串")
			},
		},
		{
			name:  "多个参数",
			parts: []string{"a", "b", "c", "d", "e"},
			check: func(t *testing.T, result string) {
				require.Len(t, result, 40, "SHA1 应返回 40 字符十六进制字符串")
				// 验证参数顺序影响结果
				reversed := BuildIdentitySHA1("e", "d", "c", "b", "a")
				require.NotEqual(t, result, reversed, "参数顺序不同应产生不同 hash")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildIdentitySHA1(tt.parts...)
			require.Len(t, result, 40, "SHA1 应返回 40 字符十六进制字符串")
			tt.check(t, result)
		})
	}
}

// ---------------------------------------------------------------------------
// ClaimOrCreate 测试
// ---------------------------------------------------------------------------

func TestClaimOrCreate(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(t *testing.T) // 预置数据
		typ       string
		identity  string
		id        string
		totalBytes int64
		data      any
		wantAttached bool
		wantErr   bool
	}{
		{
			name:      "新任务创建",
			setup:     func(t *testing.T) { model.InitTestDB(t) },
			typ:       TaskTypeDownload,
			identity:  "new-task-identity",
			id:        "",
			totalBytes: 1024,
			data:      DownloadData{FSID: 100, Path: "/test"},
			wantAttached: false,
			wantErr:   false,
		},
		{
			name: "已有运行中任务-附着",
			setup: func(t *testing.T) {
				model.InitTestDB(t)
				// 先创建一个运行中的任务
				_, _, err := ClaimOrCreate(context.Background(), TaskTypeDownload, "alive-identity", "", 1024, nil)
				require.NoError(t, err)
			},
			typ:       TaskTypeDownload,
			identity:  "alive-identity",
			id:        "",
			totalBytes: 1024,
			data:      nil,
			wantAttached: true,
			wantErr:   false,
		},
		{
			name: "已有陈旧任务-接管",
			setup: func(t *testing.T) {
				model.InitTestDB(t)
				// 创建一个陈旧任务（心跳时间超过 15 秒）
				db, _ := model.GetDB()
				task := model.NewTask("stale-id", TaskTypeDownload, "stale-identity", 1024, 99999, "old-host", 0, "")
				task.UpdateTime = time.Now().Add(-30 * time.Second).Format(time.RFC3339)
				db.Create(task)
			},
			typ:       TaskTypeDownload,
			identity:  "stale-identity",
			id:        "",
			totalBytes: 2048,
			data:      nil,
			wantAttached: false,
			wantErr:   false,
		},
		{
			name: "不同identity创建不同任务",
			setup: func(t *testing.T) {
				model.InitTestDB(t)
			},
			typ:       TaskTypeDownload,
			identity:  "identity-alpha",
			id:        "",
			totalBytes: 1024,
			data:      nil,
			wantAttached: false,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup(t)
			ctx := context.Background()

			taskID, attached, err := ClaimOrCreate(ctx, tt.typ, tt.identity, tt.id, tt.totalBytes, tt.data)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotEmpty(t, taskID, "taskID 不应为空")
			require.Equal(t, tt.wantAttached, attached)

			// 验证任务确实存在于数据库中
			task, getErr := Get(ctx, taskID)
			require.NoError(t, getErr)
			require.Equal(t, tt.identity, task.Identity)
		})
	}
}

// ---------------------------------------------------------------------------
// Heartbeat 测试
// ---------------------------------------------------------------------------

func TestHeartbeat(t *testing.T) {
	tests := []struct {
		name             string
		setup            func(t *testing.T) (taskID string)
		hb               HeartbeatData
		wantCancel       bool
		wantErr          bool
	}{
		{
			name: "正常心跳-更新进度",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				taskID, _, err := ClaimOrCreate(context.Background(), TaskTypeDownload, "hb-normal", "", 1024, nil)
				require.NoError(t, err)
				return taskID
			},
			hb: HeartbeatData{
				DownloadedBytes: 512,
				TotalBytes:      1024,
				Progress:        0.5,
				SpeedBPS:        10240,
				ETASeconds:      50,
			},
			wantCancel: false,
			wantErr:    false,
		},
		{
			name: "任务已被取消-返回cancelRequested",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				taskID, _, err := ClaimOrCreate(context.Background(), TaskTypeDownload, "hb-canceled", "", 1024, nil)
				require.NoError(t, err)
				// 取消任务
				err = Cancel(context.Background(), taskID)
				require.NoError(t, err)
				return taskID
			},
			hb: HeartbeatData{
				DownloadedBytes: 100,
				TotalBytes:      1024,
				Progress:        0.1,
			},
			wantCancel: true,
			wantErr:    false,
		},
		{
			name: "不存在的taskID-返回错误",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				return "non-existent-id"
			},
			hb: HeartbeatData{
				DownloadedBytes: 0,
				TotalBytes:      0,
				Progress:        0,
			},
			wantCancel: false,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taskID := tt.setup(t)
			ctx := context.Background()

			cancelRequested, err := Heartbeat(ctx, taskID, tt.hb)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantCancel, cancelRequested)

			// 验证进度字段已更新
			if !tt.wantCancel {
				task, getErr := Get(ctx, taskID)
				require.NoError(t, getErr)
				require.Equal(t, tt.hb.DownloadedBytes, task.DownloadedBytes)
				require.Equal(t, tt.hb.TotalBytes, task.TotalBytes)
				require.InDelta(t, tt.hb.Progress, task.Progress, 0.001)
				require.Equal(t, tt.hb.SpeedBPS, task.SpeedBPS)
				require.Equal(t, tt.hb.ETASeconds, task.ETASeconds)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Get 测试
// ---------------------------------------------------------------------------

func TestGet(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) (taskID string)
		wantErr bool
	}{
		{
			name: "taskID存在-返回正确Task",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				taskID, _, err := ClaimOrCreate(context.Background(), TaskTypeDownload, "get-exist", "", 2048, nil)
				require.NoError(t, err)
				return taskID
			},
			wantErr: false,
		},
		{
			name: "taskID不存在-返回ErrRecordNotFound",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				return "non-existent-id"
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taskID := tt.setup(t)
			ctx := context.Background()

			task, err := Get(ctx, taskID)

			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, task)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, task)
			require.Equal(t, taskID, task.ID)
		})
	}
}

// ---------------------------------------------------------------------------
// ListRunning 测试
// ---------------------------------------------------------------------------

func TestListRunning(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(t *testing.T)
		wantCount int
	}{
		{
			name: "只返回运行中的任务",
			setup: func(t *testing.T) {
				model.InitTestDB(t)
				ctx := context.Background()

				// 创建运行中的任务
				id1, _, err := ClaimOrCreate(ctx, TaskTypeDownload, "list-run-1", "", 1024, nil)
				require.NoError(t, err)

				// 创建另一个运行中的任务
				_, _, err = ClaimOrCreate(ctx, TaskTypeDownload, "list-run-2", "", 2048, nil)
				require.NoError(t, err)

				// 完成第一个任务
				err = Complete(ctx, id1)
				require.NoError(t, err)
			},
			wantCount: 1,
		},
		{
			name: "无运行中任务",
			setup: func(t *testing.T) {
				model.InitTestDB(t)
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup(t)
			ctx := context.Background()

			list, err := ListRunning(ctx)
			require.NoError(t, err)
			require.Len(t, list, tt.wantCount)
		})
	}
}

// ---------------------------------------------------------------------------
// Cancel 测试
// ---------------------------------------------------------------------------

func TestCancel(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) (taskID string)
		wantErr bool
	}{
		{
			name: "取消运行中任务",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				taskID, _, err := ClaimOrCreate(context.Background(), TaskTypeDownload, "cancel-test", "", 1024, nil)
				require.NoError(t, err)
				return taskID
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taskID := tt.setup(t)
			ctx := context.Background()

			err := Cancel(ctx, taskID)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			// 验证 cancel_requested 被设置为 1
			task, getErr := Get(ctx, taskID)
			require.NoError(t, getErr)
			require.Equal(t, int(1), task.CancelRequested)
		})
	}
}

// ---------------------------------------------------------------------------
// Complete 测试
// ---------------------------------------------------------------------------

func TestComplete(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) (taskID string)
		wantErr bool
	}{
		{
			name: "完成运行中任务",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				taskID, _, err := ClaimOrCreate(context.Background(), TaskTypeDownload, "complete-test", "", 1024, nil)
				require.NoError(t, err)
				return taskID
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taskID := tt.setup(t)
			ctx := context.Background()

			err := Complete(ctx, taskID)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			// 验证状态变为已完成
			task, getErr := Get(ctx, taskID)
			require.NoError(t, getErr)
			require.Equal(t, statusCompleted, task.Status)
		})
	}
}

// ---------------------------------------------------------------------------
// Fail 测试
// ---------------------------------------------------------------------------

func TestFail(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) (taskID string)
		errMsg  string
		wantErr bool
	}{
		{
			name: "标记任务失败",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				taskID, _, err := ClaimOrCreate(context.Background(), TaskTypeDownload, "fail-test", "", 1024, nil)
				require.NoError(t, err)
				return taskID
			},
			errMsg:  "网络超时",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taskID := tt.setup(t)
			ctx := context.Background()

			err := Fail(ctx, taskID, tt.errMsg)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			// 验证状态变为失败且 error 字段有值
			task, getErr := Get(ctx, taskID)
			require.NoError(t, getErr)
			require.Equal(t, statusFailed, task.Status)
			require.Equal(t, tt.errMsg, task.Error)
		})
	}
}

// ---------------------------------------------------------------------------
// SetCanceled 测试
// ---------------------------------------------------------------------------

func TestSetCanceled(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) (taskID string)
		wantErr bool
	}{
		{
			name: "设置任务为已取消状态",
			setup: func(t *testing.T) string {
				model.InitTestDB(t)
				taskID, _, err := ClaimOrCreate(context.Background(), TaskTypeDownload, "setcancel-test", "", 1024, nil)
				require.NoError(t, err)
				return taskID
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taskID := tt.setup(t)
			ctx := context.Background()

			err := SetCanceled(ctx, taskID)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			// 验证状态变为已取消
			task, getErr := Get(ctx, taskID)
			require.NoError(t, getErr)
			require.Equal(t, statusCanceled, task.Status)
		})
	}
}

// ---------------------------------------------------------------------------
// isAlive 测试（未导出函数，同包测试可直接调用）
// ---------------------------------------------------------------------------

func TestIsAlive(t *testing.T) {
	tests := []struct {
		name     string
		task     model.Task
		expected bool
	}{
		{
			name: "心跳时间在15秒内-返回true",
			task: model.Task{
				UpdateTime: time.Now().Format(time.RFC3339),
				PID:        0,
			},
			expected: true,
		},
		{
			name: "心跳时间超过15秒且进程不存在-返回false",
			task: model.Task{
				UpdateTime: time.Now().Add(-30 * time.Second).Format(time.RFC3339),
				PID:        99999, // 不存在的 PID
			},
			expected: false,
		},
		{
			name: "心跳时间超过15秒但当前进程PID-返回true",
			task: model.Task{
				UpdateTime: time.Now().Add(-30 * time.Second).Format(time.RFC3339),
				PID:        1, // init 进程，始终存在
			},
			expected: true,
		},
		{
			name: "无效的UpdateTime格式且PID为0-返回false",
			task: model.Task{
				UpdateTime: "invalid-time",
				PID:        0,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAlive(tt.task)
			require.Equal(t, tt.expected, result)
		})
	}
}

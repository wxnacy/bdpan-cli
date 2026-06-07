package handler

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wxnacy/bdpan-cli/internal/dto"
)

// TestGetRequest_Singleton 验证 GetRequest 返回非 nil 实例且两次调用返回同一实例。
func TestGetRequest_Singleton(t *testing.T) {
	setupTest(t)
	t.Setenv("WGO_TEST_REQUEST_ID", "singleton-test")

	req1, err := GetRequest()
	require.NoError(t, err)
	require.NotNil(t, req1)
	require.Equal(t, "singleton-test", req1.ID)

	req2, err := GetRequest()
	require.NoError(t, err)
	require.Same(t, req1, req2, "两次调用应返回同一实例（单例模式）")
}

// TestGetRequest_IDNotEmpty 验证 ID 字段非空。
func TestGetRequest_IDNotEmpty(t *testing.T) {
	setupTest(t)

	req, err := GetRequest()
	require.NoError(t, err)
	require.NotEmpty(t, req.ID, "Request ID 不应为空")
}

// TestRequest_GetConfigPath_ConfigSet 测试 GlobalReq.Config 已设置时直接返回。
func TestRequest_GetConfigPath_ConfigSet(t *testing.T) {
	r := &Request{
		ID: "test",
		GlobalReq: dto.GlobalReq{
			Config: "/custom/path/config.yml",
		},
	}

	path, err := r.GetConfigPath()
	require.NoError(t, err)
	require.Equal(t, "/custom/path/config.yml", path)
}

// TestRequest_GetConfigPath_ConfigEmpty 测试 GlobalReq.Config 为空时返回默认路径。
func TestRequest_GetConfigPath_ConfigEmpty(t *testing.T) {
	r := &Request{
		ID:        "test",
		GlobalReq: dto.GlobalReq{},
	}

	path, err := r.GetConfigPath()
	if err == nil {
		require.Contains(t, path, "bdpan-cli", "默认路径应包含 bdpan-cli")
		require.Contains(t, path, "config.yml", "默认路径应包含 config.yml")
	}
}

// TestResetRequestState_Effective 验证重置后 GetRequest 返回新实例。
func TestResetRequestState_Effective(t *testing.T) {
	setupTest(t)
	t.Setenv("WGO_TEST_REQUEST_ID", "before-reset")

	req1, err := GetRequest()
	require.NoError(t, err)
	require.Equal(t, "before-reset", req1.ID)

	ResetRequestState()

	t.Setenv("WGO_TEST_REQUEST_ID", "after-reset")
	req2, err := GetRequest()
	require.NoError(t, err)
	require.Equal(t, "after-reset", req2.ID)
	require.NotSame(t, req1, req2, "重置后应返回新实例")
}

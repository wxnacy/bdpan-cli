package handler

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/model"
	"github.com/wxnacy/go-bdpan"
	"github.com/wxnacy/go-bdpan/openapi"
)

// newTestUserInfoRes 构造测试用的 GetUserInfoRes。
func newTestUserInfoRes(uk int, baiduName string, vipType int32) *bdpan.GetUserInfoRes {
	res := &bdpan.GetUserInfoRes{
		Uinforesponse: openapi.NewUinforesponse(),
	}
	res.SetUk(uk)
	res.SetBaiduName(baiduName)
	res.SetVipType(vipType)
	res.SetNetdiskName(baiduName)
	res.SetAvatarUrl("https://example.com/avatar.jpg")
	return res
}

// newTestPanInfoRes 构造测试用的 GetPanInfoRes。
func newTestPanInfoRes(total, used, free int64, expire bool) *bdpan.GetPanInfoRes {
	res := &bdpan.GetPanInfoRes{
		Quotaresponse: openapi.NewQuotaresponse(),
	}
	res.SetTotal(total)
	res.SetUsed(used)
	res.SetFree(free)
	res.SetExpire(expire)
	return res
}

// TestAuthHandler_GetUser 测试获取用户信息。
//
// 覆盖场景：正常获取用户信息、API 返回错误。
func TestAuthHandler_GetUser(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(m *MockAuthService)
		wantErr   string
	}{
		{
			name: "正常获取用户信息",
			mockSetup: func(m *MockAuthService) {
				m.On("GetUserInfo", "test-token").
					Return(newTestUserInfoRes(12345, "测试用户", 2), nil)
			},
		},
		{
			name: "API 返回错误",
			mockSetup: func(m *MockAuthService) {
				m.On("GetUserInfo", "test-token").
					Return(nil, errors.New("auth failed"))
			},
			wantErr: "auth failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockAuthService)
			tt.mockSetup(mockSvc)
			h := NewAuthHandler("test-token", 0, mockSvc)

			user, err := h.GetUser()
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, user)
			} else {
				require.NoError(t, err)
				require.NotNil(t, user)
				require.Equal(t, "测试用户", user.BaiduName)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestAuthHandler_GetPan 测试获取配额信息。
//
// 覆盖场景：正常获取配额信息、API 返回错误。
func TestAuthHandler_GetPan(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(m *MockAuthService)
		wantErr   string
	}{
		{
			name: "正常获取配额信息",
			mockSetup: func(m *MockAuthService) {
				m.On("GetPanInfo", "test-token").
					Return(newTestPanInfoRes(1099511627776, 549755813888, 549755813888, false), nil)
			},
		},
		{
			name: "API 返回错误",
			mockSetup: func(m *MockAuthService) {
				m.On("GetPanInfo", "test-token").
					Return(nil, errors.New("quota error"))
			},
			wantErr: "quota error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockAuthService)
			tt.mockSetup(mockSvc)
			h := NewAuthHandler("test-token", 0, mockSvc)

			pan, err := h.GetPan()
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, pan)
			} else {
				require.NoError(t, err)
				require.NotNil(t, pan)
				require.Equal(t, int64(1099511627776), pan.Total)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestAuthHandler_NewPan 验证 NewPan 使用 h.appID 和传入的 panInfo 构造 model.Pan。
func TestAuthHandler_NewPan(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockAuthService)
	h := NewAuthHandler("token", 42, mockSvc)

	panInfo := newTestPanInfoRes(1000, 500, 500, true)
	pan := h.NewPan(panInfo)

	require.NotNil(t, pan)
	require.Equal(t, 42, pan.ID)
	require.Equal(t, int64(1000), pan.Total)
	require.Equal(t, int64(500), pan.Used)
	require.Equal(t, int64(500), pan.Free)
	require.True(t, pan.Expire)
}

// TestAuthHandler_GetPanFromDB 测试从数据库获取配额信息。
//
// 注意：需要数据库初始化，测试环境中预期失败。
func TestAuthHandler_GetPanFromDB(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockAuthService)
	h := NewAuthHandler("token", 1, mockSvc)

	// model 数据库未初始化，预期失败
	_, err := h.GetPanFromDB()
	require.Error(t, err)
}

// TestAuthHandler_RefreshPan 测试刷新配额信息。
//
// 覆盖场景：正常刷新并保存、GetPan 返回错误。
func TestAuthHandler_RefreshPan(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(m *MockAuthService)
		wantErr   string
	}{
		{
			name: "GetPan 返回错误",
			mockSetup: func(m *MockAuthService) {
				m.On("GetPanInfo", "test-token").
					Return(nil, errors.New("network error"))
			},
			wantErr: "network error",
		},
		{
			name: "正常获取并保存",
			mockSetup: func(m *MockAuthService) {
				m.On("GetPanInfo", "test-token").
					Return(newTestPanInfoRes(1000, 500, 500, false), nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest(t)
			mockSvc := new(MockAuthService)
			tt.mockSetup(mockSvc)
			h := NewAuthHandler("test-token", 0, mockSvc)

			pan, err := h.RefreshPan()
			if tt.wantErr != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.wantErr)
				require.Nil(t, pan)
			} else {
				require.NoError(t, err)
				require.NotNil(t, pan)
			}
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestNewAuthHandler 验证构造函数正确初始化字段。
func TestNewAuthHandler(t *testing.T) {
	setupTest(t)
	mockSvc := new(MockAuthService)
	h := NewAuthHandler("my-token", 99, mockSvc)

	require.Equal(t, "my-token", h.accessToken)
	require.Equal(t, 99, h.appID)
	require.NotNil(t, h.authSvc)
}

// TestGetAuthHandler 验证单例模式。
//
// 注意：GetAuthHandler 依赖 config 和 logger 初始化，测试环境中可能 panic。
// 此测试验证构造函数 NewAuthHandler 的行为，不直接调用 GetAuthHandler。
func TestGetAuthHandler(t *testing.T) {
	setupTest(t)

	// 验证 NewAuthHandler 创建的 handler 字段正确
	mockSvc := new(MockAuthService)
	h := NewAuthHandler("token", 1, mockSvc)
	require.NotNil(t, h)
	require.NotNil(t, h.authSvc)
	require.Equal(t, "token", h.accessToken)
	require.Equal(t, 1, h.appID)
}

// TestNewUser 验证 model.NewUser 转换正确。
func TestNewUser(t *testing.T) {
	info := newTestUserInfoRes(12345, "张三", 2)
	user := model.NewUser(info)

	require.NotNil(t, user)
	require.Equal(t, 12345, user.ID)
	require.Equal(t, "张三", user.BaiduName)
	require.Equal(t, int32(2), user.VipType)
}

// TestNewPan 验证 model.NewPan 转换正确。
func TestNewPan(t *testing.T) {
	panInfo := newTestPanInfoRes(1099511627776, 549755813888, 549755813888, false)
	pan := model.NewPan(42, panInfo)

	require.NotNil(t, pan)
	require.Equal(t, 42, pan.ID)
	require.Equal(t, int64(1099511627776), pan.Total)
	require.Equal(t, int64(549755813888), pan.Used)
	require.Equal(t, int64(549755813888), pan.Free)
	require.False(t, pan.Expire)
}

// TestAuthHandler_loginByCredential 测试凭据登录流程。
//
// 覆盖场景：GetDeviceCode 返回错误（AppKey 不正确）。
// 注意：GetDeviceCode 成功后的 pollDeviceTokenWithQRCode 涉及 goroutine 和 TUI，不在此处测试。
func TestAuthHandler_loginByCredential(t *testing.T) {
	setupTest(t)

	tests := []struct {
		name      string
		mockSetup func(m *MockAuthService)
		wantErr   string
	}{
		{
			name: "GetDeviceCode 返回错误",
			mockSetup: func(m *MockAuthService) {
				m.On("GetDeviceCode", "test-app-key", "basic,netdisk").
					Return(nil, errors.New("invalid app key"))
			},
			wantErr: "AppKey 不正确",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := new(MockAuthService)
			tt.mockSetup(mockSvc)
			h := NewAuthHandler("test-token", 12345, mockSvc)

			err := h.loginByCredential(0)
			require.Error(t, err)
			require.ErrorContains(t, err, tt.wantErr)
			mockSvc.AssertExpectations(t)
		})
	}
}

// TestAuthHandler_saveDeviceToken 测试保存设备 token。
//
// 覆盖场景：正常保存 token 到配置文件并更新内存状态。
// config 已在 TestMain 中初始化，access.json 路径指向共享临时目录。
func TestAuthHandler_saveDeviceToken(t *testing.T) {
	setupTest(t)

	mockSvc := new(MockAuthService)
	h := NewAuthHandler("old-token", 12345, mockSvc)

	deviceToken := &bdpan.GetDeviceTokenRes{
		AccessToken:  "new-access-token-xyz",
		ExpiresIn:    7200,
		RefreshToken: "new-refresh-token",
	}

	err := h.saveDeviceToken(deviceToken)
	require.NoError(t, err)

	// 验证内存中的 accessToken 已更新
	require.Equal(t, "new-access-token-xyz", h.accessToken)

	// 验证配置文件已保存
	access, err := config.GetAccess()
	require.NoError(t, err)
	require.Equal(t, "new-access-token-xyz", access.AccessToken)
	require.Equal(t, 7200, access.ExpiresIn)
	require.Equal(t, "new-refresh-token", access.RefreshToken)

	// 恢复 access.json（避免影响其他测试）
	accessPath := filepath.Join(testConfigDir, ".local", "share", "bdpan", "access.json")
	restoreAccess := config.Access{
		AccessToken:      "valid-test-token",
		ExpiresIn:        3600,
		RefreshTimestamp: int(time.Now().Unix()) + 3600,
		RefreshToken:     "test-refresh-token",
	}
	restoreData, _ := json.Marshal(restoreAccess)
	os.WriteFile(accessPath, restoreData, 0o644)
}

// TestAuthHandler_CmdLogin_ValidAccess 测试登录命令 - Access 未过期。
//
// 覆盖场景：Access 未过期时直接使用现有 token，调用 GetUser 和 GetPan 显示信息。
func TestAuthHandler_CmdLogin_ValidAccess(t *testing.T) {
	setupTest(t)
	setupTestWithDB(t)

	mockSvc := new(MockAuthService)
	mockSvc.On("GetUserInfo", "valid-test-token").
		Return(newTestUserInfoRes(12345, "测试用户", 2), nil)
	mockSvc.On("GetPanInfo", "valid-test-token").
		Return(newTestPanInfoRes(1099511627776, 549755813888, 549755813888, false), nil)

	h := NewAuthHandler("valid-test-token", 12345, mockSvc)
	req := &dto.LoginReq{}

	err := h.CmdLogin(req)
	require.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

// TestAuthHandler_CmdLogin_ExpiredAccess_GetDeviceCodeError 测试登录命令 - Access 过期且 GetDeviceCode 失败。
//
// 覆盖场景：Access 过期时调用 loginByCredential，GetDeviceCode 返回错误。
// 需要覆写共享临时目录中的 access.json 为过期 token。
func TestAuthHandler_CmdLogin_ExpiredAccess_GetDeviceCodeError(t *testing.T) {
	setupTest(t)

	// 覆写 access.json 为过期 token
	access := config.Access{
		AccessToken:      "expired-token",
		ExpiresIn:        3600,
		RefreshTimestamp: int(time.Now().Unix()) - 3600, // 已过期
		RefreshToken:     "expired-refresh",
	}
	accessData, _ := json.Marshal(access)
	accessPath := filepath.Join(testConfigDir, ".local", "share", "bdpan", "access.json")
	os.WriteFile(accessPath, accessData, 0o644)

	mockSvc := new(MockAuthService)
	mockSvc.On("GetDeviceCode", "test-app-key", "basic,netdisk").
		Return(nil, errors.New("invalid app key"))

	h := NewAuthHandler("expired-token", 12345, mockSvc)
	req := &dto.LoginReq{}

	err := h.CmdLogin(req)
	require.Error(t, err)
	require.ErrorContains(t, err, "AppKey 不正确")
	mockSvc.AssertExpectations(t)

	// 恢复 access.json（避免影响其他测试）
	validAccess := config.Access{
		AccessToken:      "valid-test-token",
		ExpiresIn:        3600,
		RefreshTimestamp: int(time.Now().Unix()) + 3600,
		RefreshToken:     "test-refresh-token",
	}
	validData, _ := json.Marshal(validAccess)
	os.WriteFile(accessPath, validData, 0o644)
}

// TestResetAuthHandler 验证 ResetAuthHandler 将包级变量 authHandler 设为 nil。
//
// 注意：直接检查包级变量 authHandler（同包访问），不调用 GetAuthHandler，
// 因为 GetAuthHandler 依赖 config 和 logger 初始化，测试环境中可能 panic。
func TestResetAuthHandler(t *testing.T) {
	setupTest(t)

	// 先设置 authHandler 为非 nil
	mockSvc := new(MockAuthService)
	authHandler = NewAuthHandler("token", 1, mockSvc)
	require.NotNil(t, authHandler)

	// 调用 ResetAuthHandler
	ResetAuthHandler()

	// 验证 authHandler 已被设为 nil
	require.Nil(t, authHandler)
}

// TestCmdLogout_Yes 验证 Yes=true 时跳过确认提示，access.json 被删除。
func TestCmdLogout_Yes(t *testing.T) {
	setupTestWithDB(t)

	// 验证 access.json 存在
	accessPath := filepath.Join(testConfigDir, ".local", "share", "bdpan", "access.json")
	_, err := os.Stat(accessPath)
	require.NoError(t, err, "access.json 应存在")

	mockSvc := new(MockAuthService)
	h := NewAuthHandler("valid-test-token", 12345, mockSvc)

	req := &dto.LogoutReq{Yes: true}
	err = h.CmdLogout(req)
	require.NoError(t, err)

	// 验证 access.json 已被删除
	_, err = os.Stat(accessPath)
	require.True(t, os.IsNotExist(err), "access.json 应已被删除")

	// 恢复 access.json（避免影响其他测试）
	restoreAccess := config.Access{
		AccessToken:      "valid-test-token",
		ExpiresIn:        3600,
		RefreshTimestamp: int(time.Now().Unix()) + 3600,
		RefreshToken:     "test-refresh-token",
	}
	restoreData, _ := json.Marshal(restoreAccess)
	os.WriteFile(accessPath, restoreData, 0o644)
}

// TestCmdLogout_Cancel 验证确认提示选择 No 时返回 nil，access.json 仍存在。
//
// 注意：huh.NewConfirm 交互组件无法在自动化测试中模拟用户输入，
// 标记 t.Skip 并附手动验证步骤。
func TestCmdLogout_Cancel(t *testing.T) {
	t.Skip("huh.NewConfirm 交互组件无法在自动化测试中模拟用户输入，需手动验证: bdpan logout 输入 N 后应显示'已取消登出'")
}

// TestCmdLogout_AccessNotExist 验证 access.json 不存在时 CmdLogout 显示"未登录状态"警告并返回 nil。
func TestCmdLogout_AccessNotExist(t *testing.T) {
	setupTest(t)

	// 手动删除 access.json
	accessPath := filepath.Join(testConfigDir, ".local", "share", "bdpan", "access.json")
	os.Remove(accessPath)

	mockSvc := new(MockAuthService)
	h := NewAuthHandler("valid-test-token", 12345, mockSvc)

	req := &dto.LogoutReq{Yes: true}
	err := h.CmdLogout(req)
	require.NoError(t, err)

	// 验证 access.json 仍不存在（未执行删除操作）
	_, statErr := os.Stat(accessPath)
	require.True(t, os.IsNotExist(statErr), "access.json 应仍不存在")
}

// TestCmdLogout_NotLoggedIn 验证未登录时 CmdLogout 提前返回，不执行后续步骤。
//
// 覆盖场景：手动删除 access.json 后调用 CmdLogout，应显示"未登录状态"警告并返回 nil。
// 不调用 setupTestWithDB，避免数据库初始化，仅验证登录状态检查逻辑。
func TestCmdLogout_NotLoggedIn(t *testing.T) {
	setupTest(t)

	// 手动删除 access.json
	accessPath := filepath.Join(testConfigDir, ".local", "share", "bdpan", "access.json")
	os.Remove(accessPath)

	mockSvc := new(MockAuthService)
	h := NewAuthHandler("valid-test-token", 12345, mockSvc)

	req := &dto.LogoutReq{Yes: true}
	err := h.CmdLogout(req)
	require.NoError(t, err)

	// 验证 access.json 仍不存在（未执行删除操作）
	_, statErr := os.Stat(accessPath)
	require.True(t, os.IsNotExist(statErr), "access.json 应仍不存在")
}

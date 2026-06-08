package dto

// NewLogoutReq 创建 LogoutReq 实例，KeepCredential 默认为 true。
//
// 设计说明：当前版本不区分应用凭证和用户 token，KeepCredential 字段
// 为接口一致性预留，未来多账号场景下可扩展。
func NewLogoutReq() *LogoutReq {
	return &LogoutReq{
		KeepCredential: true,
	}
}

// LogoutReq 登出命令请求参数。
//
// 字段说明：
//   - Yes: 跳过确认提示，直接执行登出
//   - KeepCredential: 保留应用凭证（AppID/AppKey/SecretKey），默认 true
type LogoutReq struct {
	Yes            bool
	KeepCredential bool
}

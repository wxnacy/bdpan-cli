package handler

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/dto"
)

var (
	request     *Request
	onceRequest sync.Once
)

// ResetRequestState 重置 Request 单例状态，用于测试。
// 测试中调用此函数可确保每个测试用例获得干净的 Request 状态。
func ResetRequestState() {
	request = nil
	onceRequest = sync.Once{}
}

// GetRequest 返回全局 Request 单例。
// 使用 sync.Once 保证只初始化一次，始终返回非 nil 实例。
func GetRequest() (*Request, error) {
	if request == nil {
		onceRequest.Do(func() {
			requestId := fmt.Sprintf("bdpan%d", time.Now().UnixMicro())
			envID := os.Getenv("WGO_TEST_REQUEST_ID")
			if envID != "" {
				requestId = envID
			}
			request = &Request{
				ID: requestId,
			}
		})
	}
	return request, nil
}

type Request struct {
	ID        string
	GlobalReq dto.GlobalReq
}

// GetConfigPath 返回配置文件路径。
// 优先使用命令行参数指定的路径，否则返回默认路径。
// 若获取默认路径失败，返回 error 而非 panic。
func (r Request) GetConfigPath() (string, error) {
	if r.GlobalReq.Config != "" {
		return r.GlobalReq.Config, nil
	}
	configPath, err := config.GetDefaultConfigPath()
	if err != nil {
		return "", fmt.Errorf("获取配置路径失败: %w", err)
	}
	return configPath, nil
}

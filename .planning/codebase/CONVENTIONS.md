# 代码规范

**分析日期：** 2026-06-06

## 命名规范

**文件命名：**
- 使用小写字母 + 下划线分隔（snake_case）
- 示例：`file.go`、`config_test.go`、`chunk_downloader.go`
- 测试文件：以 `_test.go` 后缀命名，与被测文件同包

**函数/方法命名：**
- 使用驼峰命名法（camelCase）
- 公开函数首字母大写（PascalCase）：`GetFileHandler()`、`NewChunkDownloader()`
- 私有函数首字母小写：`formatPath()`、`checkResume()`
- 方法名简洁明了：`Start()`、`SetConcurrency()`、`EnableTUI()`

**变量命名：**
- 使用驼峰命名法（camelCase）
- 常量使用全大写 + 下划线：`DefaultChunkSize`、`MinChunkSize`
- 临时变量可使用短名称：`f`（file）、`p`（path）、`d`（downloader）
- 结构体字段使用 PascalCase：`AccessToken`、`OutputPath`

**包命名：**
- 使用简短、有意义的小写单词
- 避免下划线和混合大小写
- 示例：`handler`、`model`、`config`、`downloader`

## 代码风格

**格式化：**
- 使用标准 `gofmt` 格式化
- 缩进使用 Tab（Go 标准）
- 每行不超过 120 个字符（建议，非强制）

**结构体定义：**
```go
// ChunkDownloader 分片下载器
//
// 功能：
// - 支持多线程分片下载
// - 支持断点续传
// - 支持进度回调
type ChunkDownloader struct {
    URL           string           // 下载 URL
    OutputPath    string           // 输出文件路径
    CacheDir      string           // 缓存目录
    ChunkSize     int64            // 分片大小
    Concurrency   int              // 并发数
    client        *http.Client     // HTTP 客户端
    mu            sync.Mutex       // 互斥锁
}
```

**函数设计：**
- 函数长度适中（建议 < 100 行）
- 复杂逻辑使用步骤注释：
  ```go
  // 1. 获取文件总大小
  // 2. 计算分片信息
  // 3. 创建缓存目录
  // 4. 并发下载分片
  ```
- 使用闭包捕获外部变量：
  ```go
  go func(fileInfo *bdpan.FileInfo) {
      defer wg.Done()
      // ...
  }(f)
  ```

## 错误处理

**错误返回模式：**
- 函数返回 `(result, error)` 对
- 错误检查后立即返回：
  ```go
  if err != nil {
      return nil, fmt.Errorf("查找文件失败: %w", err)
  }
  ```

**错误包装：**
- 使用 `fmt.Errorf` 包装错误，添加上下文信息
- 使用 `%w` 动词保留原始错误链：
  ```go
  return "", fmt.Errorf("获取文件列表失败: %w", err)
  ```

**哨兵错误：**
- 定义包级错误变量：
  ```go
  var ErrUserCanceled = errors.New("user_canceled")
  var ErrLoginTimeout = errors.New("login_timeout")
  ```
- 使用 `errors.Is()` 进行错误匹配：
  ```go
  if errors.Is(err, context.Canceled) {
      fmt.Println("\n✗ 下载已取消")
      return nil
  }
  ```

**错误消息：**
- 使用中文描述错误原因
- 提供用户友好的错误信息
- 详细错误记录到日志：
  ```go
  logger.Errorf("下载文件失败: %v", err)
  return fmt.Errorf("网络原因下载失败，请重试，具体报错请通过 bdpan log 命令查看")
  ```

## 日志规范

**日志框架：**
- 使用 `logrus` 作为日志库
- 通过 `internal/logger` 包封装全局日志函数

**日志级别：**
- `Debugf`：调试信息，详细流程日志
- `Infof`：一般信息，关键步骤记录
- `Errorf`：错误信息，异常情况记录
- `Printf`：用户可见信息（同时写入日志）

**日志模式：**
```go
// 包级别日志函数
logger.Infof("文件总大小: %d bytes (%.2f MB)", totalSize, float64(totalSize)/1024/1024)
logger.Errorf("下载文件失败: %v", err)
logger.Printf("你好, %s(%s)", userInfo.BaiduName, userInfo.GetVipName())
```

**日志内容：**
- 记录关键操作步骤
- 记录性能指标（耗时）
- 记录错误详情
- 用户操作结果

## 导入组织

**导入顺序：**
1. 标准库
2. 第三方库
3. 项目内部包

**示例：**
```go
import (
    "context"
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "sync"
    "time"

    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/huh"
    "github.com/wxnacy/bdpan-cli/internal/api"
    "github.com/wxnacy/bdpan-cli/internal/config"
    "github.com/wxnacy/bdpan-cli/internal/dto"
    "github.com/wxnacy/bdpan-cli/internal/logger"
    "github.com/wxnacy/bdpan-cli/internal/model"
    "github.com/wxnacy/bdpan-cli/pkg/bdtools"
    "github.com/wxnacy/go-bdpan"
    "github.com/wxnacy/go-tools"
)
```

## 注释规范

**文档注释：**
- 使用 `//` 注释，放在被注释对象之前
- 复杂函数提供详细说明：
  ```go
  // DownloadDir 下载文件夹
  //
  // 参数：
  // - file: 查询到的百度文件夹实例
  // - req: 具体字段描述见 cmd/download.go init() 中每个 cobra.Command 初始化 usage 字段
  //
  // 返回：
  // - string: 下载的文件夹路径
  // - error: 错误信息
  //
  // 实现逻辑：
  // 1. 获取文件夹下的所有文件列表（递归）
  // 2. 使用 `bdtools.BatchGetFileInfos` 批量获取文件详情
  // 3. 并发下载文件，默认并发数 3
  func (h *FileHandler) DownloadDir(file *bdpan.FileInfo, req *dto.DownloadReq) (string, error) {
  ```

**行内注释：**
- 解释复杂逻辑
- 标注重要步骤
- 使用中文注释（与项目风格一致）

**TODO 注释：**
- 使用 `// TODO:` 前缀
- 示例：`// TODO: 更新帮助文档`

## 设计模式

**单例模式：**
- 使用包级变量 + `sync.Once` 实现：
  ```go
  var (
      fileHandler *FileHandler
      authHandler *AuthHandler
  )

  func GetFileHandler() *FileHandler {
      if fileHandler == nil {
          fileHandler = &FileHandler{
              accessToken: config.GetAccessToken(),
              limit:       1000,
          }
      }
      return fileHandler
  }
  ```

**建造者模式：**
- 链式调用配置：
  ```go
  d := downloader.NewChunkDownloader(url, outputPath, cacheDir)
  d.SetConcurrency(4)
  d.EnableTUI(filename)
  d.SetProgressFunc(func(downloaded, total int64) {
      // ...
  })
  ```

**选项模式：**
- 使用函数参数传递选项：
  ```go
  bdtools.UploadFile(
      h.accessToken,
      fromPath,
      toPath,
      gotasker.NewBubblesProgressBar(),
      bdtools.Printf(logger.Infof),
      bdtools.IsRewrite(req.IsRewrite),
  )
  ```

## 并发模式

**Goroutine 使用：**
- 使用 `sync.WaitGroup` 等待所有 goroutine 完成
- 使用 channel 限制并发数（信号量模式）：
  ```go
  sem := make(chan struct{}, concurrency)
  for _, f := range fileList {
      wg.Add(1)
      go func(fileInfo *bdpan.FileInfo) {
          defer wg.Done()
          sem <- struct{}{}        // 获取信号量
          defer func() { <-sem }() // 释放信号量
          // 处理逻辑...
      }(f)
  }
  wg.Wait()
  ```

**Context 使用：**
- 使用 `context.WithCancel` 实现任务取消
- 使用 `context.WithTimeout` 实现超时控制
- 传递 context 到 HTTP 请求：
  ```go
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()
  req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
  ```

**互斥锁：**
- 使用 `sync.Mutex` 保护共享状态
- 使用 `defer mu.Unlock()` 确保锁释放：
  ```go
  d.mu.Lock()
  d.downloadedSum += delta
  downloaded := d.downloadedSum
  d.mu.Unlock()
  ```

---

*规范分析：2026-06-06*

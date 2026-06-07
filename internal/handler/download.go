package handler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/downloader"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/bdpan-cli/internal/output"
	"github.com/wxnacy/bdpan-cli/internal/taskstore"
	"github.com/wxnacy/go-bdpan"
)

// 下载文件夹
//
// 参数：
// - file: 查询到的百度文件夹实例
// - req: 具体字段描述见 cmd/download.ga init() 中每个 cobra.Command 初始化 usage 字段
//
// 返回：
// - string: 下载的文件夹路径
// - error: 错误信息
//
// 实现逻辑：
//
// 1. 获取文件夹下的所有文件列表（递归）
// 2. 使用 `bdtools.BatchGetFileInfos` 批量获取文件详情（包含下载链接）
// 3. 并发下载文件，默认并发数 3
// 4. 显示下载进度，统计已下载/总数量
// 5. 任务检测（幂等）：使用 `taskstore.BuildIdentitySHA1("download","dir", 源目录Path, 输出目录)` 生成稳定 identity
// 6. 任务领取：`taskstore.ClaimOrCreate` 若已有"运行中且仍存活"的任务则返回 attached=true 并直接退出；否则创建/接管并返回 task_id
// 7. 心跳与取消：循环每 5s `taskstore.Heartbeat` 更新进度，若返回 cancelRequested==true 则取消父上下文协作退出
func (h *FileHandler) DownloadDir(file *bdpan.FileInfo, req *dto.DownloadReq) (string, error) {
	// 确定下载目标目录
	_, dirName := filepath.Split(file.Path)
	outputDir := filepath.Join(req.OutputDir, dirName)

	output.Infof("开始下载文件夹: %s -> %s", file.Path, outputDir)

	// 1. 获取文件夹下的所有文件
	files, err := h.GetDirAllFiles(file.Path)
	if err != nil {
		return "", fmt.Errorf("获取文件列表失败: %w", err)
	}

	// 过滤出文件（排除文件夹）
	fileList := make([]*bdpan.FileInfo, 0)
	for _, f := range files {
		if !f.IsDir() {
			fileList = append(fileList, f)
		}
	}

	output.Infof("找到 %d 个文件", len(fileList))
	if len(fileList) == 0 {
		return outputDir, nil
	}

	// 2. 批量获取文件详情（获取 Dlink）
	fsids := make([]uint64, 0, len(fileList))
	for _, f := range fileList {
		fsids = append(fsids, f.FSID)
	}

	output.Infof("正在获取文件下载链接...")
	detailFiles, err := h.fileSvc.BatchGetFileInfos(h.accessToken, fsids)
	if err != nil {
		return "", fmt.Errorf("获取文件详情失败: %w", err)
	}

	// 计算总字节数，用于聚合进度条
	var totalBytes int64
	for _, f := range detailFiles {
		totalBytes += int64(f.Size)
	}

	// ===== Task detection & claim =====
	// 任务检测：使用 taskstore.BuildIdentitySHA1 生成稳定 identity，用于任务的唯一标识
	identity := taskstore.BuildIdentitySHA1("download", "dir", file.Path, outputDir)
	// 任务数据：记录下载任务的相关信息
	tdata := taskstore.DownloadData{Path: file.Path, OutputDir: outputDir, IsDir: true}
	// 任务领取：若已有"运行中且仍存活"的任务则返回 attached=true 并直接退出；否则创建/接管并返回 task_id
	taskID, attached, err := taskstore.ClaimOrCreate(context.Background(), taskstore.TaskTypeDownload, identity, "", totalBytes, tdata)
	if err != nil {
		return "", err
	}
	// 已有任务正在运行，直接退出
	if attached {
		output.Warnf("已有下载任务正在运行: %s，使用: bdpan task status %s 查看进度", taskID, taskID)
		return "", nil
	}
	// 新创建/接管的任务，打印 task_id 便于用户后续通过命令查看
	output.Infof("任务ID: %s", taskID)

	// 3. 并发下载文件
	var (
		wg               sync.WaitGroup
		concurrency      = 3
		sem              = make(chan struct{}, concurrency)
		errChan          = make(chan error, len(detailFiles))
		successCount     int
		failedCount      int
		mu               sync.Mutex
		globalMu         sync.Mutex
		globalDownloaded int64
		progWriter       *downloader.ProgressWriter
		activeMu         sync.Mutex
		activeSet        = make(map[string]struct{})
	)

	buildActiveStatus := func() string {
		activeMu.Lock()
		defer activeMu.Unlock()
		if len(activeSet) == 0 {
			return ""
		}
		names := make([]string, 0, 3)
		for name := range activeSet {
			names = append(names, name)
			if len(names) >= 3 {
				break
			}
		}
		return "正在下载: " + strings.Join(names, " | ")
	}

	// 父级上下文与取消，统一控制所有任务
	parentCtx, parentCancel := context.WithCancel(context.Background())
	defer parentCancel()

	// 捕获 Ctrl+C，统一取消
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	canceledOnce := make(chan struct{}, 1)
	go func() {
		<-sigCh
		select {
		case canceledOnce <- struct{}{}:
			parentCancel()
		default:
		}
	}()

	// 启动聚合 TUI 进度条（按 q 或 Ctrl+C 取消所有）
	if totalBytes > 0 {
		// 仅传入文件夹名，避免标题出现重复的"下载:"前缀
		model := downloader.NewProgressModel(filepath.Base(file.Path), totalBytes, parentCancel)
		p := tea.NewProgram(model)
		progWriter = downloader.NewProgressWriter(p, totalBytes)
		go func() {
			if _, err := p.Run(); err != nil {
				logger.Errorf("目录进度条运行错误: %v", err)
			}
		}()
	}

	output.Infof("开始并发下载（并发数: %d）", concurrency)

	// ===== 5s Heartbeat to DB =====
	hbTicker := time.NewTicker(5 * time.Second)
	hbQuit := make(chan struct{})
	go func() {
		defer hbTicker.Stop()
		var last int64
		for {
			select {
			case <-hbQuit:
				return
			case <-parentCtx.Done():
				return
			case <-hbTicker.C:
				globalMu.Lock()
				cur := globalDownloaded
				globalMu.Unlock()
				delta := cur - last
				if delta < 0 {
					delta = 0
				}
				last = cur
				speed := delta / 5
				prog := 0.0
				if totalBytes > 0 {
					prog = float64(cur) / float64(totalBytes)
				}
				cancelReq, _ := taskstore.Heartbeat(context.Background(), taskID, taskstore.HeartbeatData{
					DownloadedBytes: cur,
					TotalBytes:      totalBytes,
					Progress:        prog,
					SpeedBPS:        speed,
					ETASeconds:      0,
				})
				if cancelReq {
					parentCancel()
				}
			}
		}
	}()

	for _, f := range detailFiles {
		wg.Add(1)
		go func(fileInfo *bdpan.FileInfo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// 计算目标文件路径（保持相对路径结构）
			relPath := strings.TrimPrefix(fileInfo.Path, file.Path)
			relPath = strings.TrimPrefix(relPath, "/")
			targetPath := filepath.Join(outputDir, relPath)

			// 检查文件是否已存在
			if _, err := os.Stat(targetPath); err == nil {
				if progWriter != nil {
					progWriter.UpdateStatus("✓ 文件已存在，跳过: " + relPath)
				} else {
					output.Successf("文件已存在，跳过: %s", relPath)
				}
				mu.Lock()
				successCount++
				mu.Unlock()
				return
			}

			// 使用无 TUI 的单文件下载，继承父级上下文，统一取消
			if progWriter != nil {
				activeMu.Lock()
				activeSet[relPath] = struct{}{}
				activeMu.Unlock()
				progWriter.UpdateStatus(buildActiveStatus())
			} else {
				output.Infof("↓ 下载: %s", relPath)
			}
			if err := h.downloadSingleNoTUIWithAgg(parentCtx, fileInfo, targetPath, req.IsSync, progWriter, &globalDownloaded, &globalMu, totalBytes); err != nil {
				// 用户取消不重复打印
				if errors.Is(err, context.Canceled) {
					if progWriter != nil {
						activeMu.Lock()
						delete(activeSet, relPath)
						activeMu.Unlock()
						progWriter.UpdateStatus(buildActiveStatus())
					}
					errChan <- err
					return
				}
				errChan <- fmt.Errorf("下载 %s 失败: %w", fileInfo.Path, err)
				mu.Lock()
				failedCount++
				mu.Unlock()
				if progWriter != nil {
					activeMu.Lock()
					delete(activeSet, relPath)
					activeMu.Unlock()
					progWriter.UpdateStatus(buildActiveStatus())
				} else {
					output.Errorf("下载失败: %s - %v", relPath, err)
				}
			} else {
				mu.Lock()
				successCount++
				mu.Unlock()
				if progWriter != nil {
					activeMu.Lock()
					delete(activeSet, relPath)
					activeMu.Unlock()
					progWriter.UpdateStatus(buildActiveStatus())
				} else {
					output.Successf("下载完成: %s", relPath)
				}
			}
		}(f)
	}

	wg.Wait()
	close(errChan)

	// 统计结果
	output.Successf("下载完成！总数: %d, 成功: %d, 失败: %d, 保存目录: %s", len(detailFiles), successCount, failedCount, outputDir)

	// 结束聚合进度条
	if progWriter != nil {
		if successCount == len(detailFiles) {
			progWriter.Complete()
		}
		// 给 UI 一点渲染时间
		time.Sleep(100 * time.Millisecond)
	}

	// 如果因取消导致的错误，统一返回 context.Canceled
	for e := range errChan {
		if errors.Is(e, context.Canceled) {
			if progWriter != nil {
				progWriter.Error(context.Canceled)
				time.Sleep(100 * time.Millisecond)
			}
			close(hbQuit)
			_ = taskstore.SetCanceled(context.Background(), taskID)
			return outputDir, context.Canceled
		}
		// 返回第一个非取消错误
		if progWriter != nil {
			progWriter.Error(e)
			time.Sleep(100 * time.Millisecond)
		}
		close(hbQuit)
		_ = taskstore.Fail(context.Background(), taskID, e.Error())
		return outputDir, e
	}

	close(hbQuit)
	_ = taskstore.Complete(context.Background(), taskID)
	return outputDir, nil
}

// downloadSingleNoTUI 目录下载场景下的单文件下载（无 TUI），可继承外部上下文
func (h *FileHandler) downloadSingleNoTUI(ctx context.Context, file *bdpan.FileInfo, targetPath string, isSync bool) error {
	// 确保输出目录存在
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}

	// 创建缓存目录
	cacheDirBase, err := config.GetCacheDir()
	if err != nil {
		return err
	}
	cacheDir := filepath.Join(cacheDirBase, file.MD5)

	// 4. 创建分片下载器
	d := downloader.NewChunkDownloader(file.Dlink, targetPath, cacheDir)

	// 5. 设置并发数
	if isSync {
		d.SetConcurrency(1)
	} else {
		d.SetConcurrency(3)
	}

	// 无 TUI，不设置进度回调

	// 7. 开始下载
	if err := d.Start(); err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}

	return nil
}

func (h *FileHandler) downloadSingleNoTUIWithAgg(
	ctx context.Context,
	file *bdpan.FileInfo,
	targetPath string,
	isSync bool,
	progWriter *downloader.ProgressWriter,
	globalDownloaded *int64,
	globalMu *sync.Mutex,
	totalBytes int64,
) error {
	// 确保输出目录存在
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	// 创建缓存目录
	cacheDirBase, err := config.GetCacheDir()
	if err != nil {
		return err
	}
	cacheDir := filepath.Join(cacheDirBase, file.MD5)

	d := downloader.NewChunkDownloader(file.Dlink, targetPath, cacheDir)
	if ctx != nil {
		d.SetContext(ctx, nil)
	}
	if isSync {
		d.SetConcurrency(1)
	} else {
		d.SetConcurrency(3)
	}

	// 将该文件的进度累计到全局
	var last int64
	d.SetProgressFunc(func(downloaded, _ int64) {
		if progWriter == nil {
			return
		}
		delta := downloaded - last
		if delta <= 0 {
			return
		}
		last = downloaded
		globalMu.Lock()
		*globalDownloaded += delta
		current := *globalDownloaded
		globalMu.Unlock()
		progWriter.UpdateProgress(current, totalBytes)
	})

	return d.Start()
}

// 分片断点下载文件
//
// 参数：
// - file: 查询到的百度文件实例
// - req: 具体字段描述见 cmd/download.ga init() 中每个 cobra.Command 初始化 usage 字段
//
// 返回：
// - string: 下载的文件路径
// - error: 错误信息
//
// 实现逻辑:
//
// 1. 确定输出文件路径（优先级: OutputPath > OutputDir + filename）
// 2. 处理文件名冲突（数字后缀递增）
// 3. 创建缓存目录（使用 config.GetCacheDir() + file.MD5），下载完成后缓存目录需要一并删除
// 4. 创建分片下载器，设置分片大小为 5MB
// 5. 设置并发数（同步模式为 1，异步模式为 4）
// 6. 设置进度回调函数，显示下载进度
// 7. 开始下载，支持断点续传
// 8. 进度条样式使用 https://github.com/charmbracelet/bubbletea/tree/main/examples/progress-download
// 9. 使用file.Dlink时，必须在请求header中设置User-Agent字段为pan.baidu.com
// 10. 进度条与上下文字必须左对齐，禁止在信息行和提示行前添加前导空格
// 11. 任务检测（幂等）：使用 `taskstore.BuildIdentitySHA1("download","file", 源文件Path, 输出目录)` 生成稳定 identity，避免因目标文件重命名导致命中失败
// 12. 任务领取：`taskstore.ClaimOrCreate` 若已有"运行中且仍存活"的任务则返回 attached=true 并直接退出；否则创建/接管并返回 task_id
// 13. 心跳与取消：循环每 5s `taskstore.Heartbeat` 更新进度，若返回 cancelRequested==true 则取消下载上下文
func (h *FileHandler) DownloadFile(file *bdpan.FileInfo, req *dto.DownloadReq) (string, error) {
	// 1. 确定输出文件路径
	var outputPath string
	if req.OutputPath != "" {
		outputPath = req.OutputPath
	} else {
		_, filename := filepath.Split(file.Path)
		outputPath = filepath.Join(req.OutputDir, filename)
	}

	// 2. 处理文件名冲突
	outputPath = h.resolveOutputPath(outputPath)

	// 3. 创建缓存目录
	cacheDirBase, err := config.GetCacheDir()
	if err != nil {
		return "", err
	}
	cacheDir := filepath.Join(cacheDirBase, file.MD5)

	// ===== Task detection & claim =====
	// 注意：身份标识 identity 需保持稳定，避免因输出文件名冲突（resolveOutputPath 可能改名）
	// 导致重复执行时无法命中同一任务。这里使用"源文件路径 + 输出目录"作为幂等键。
	identity := taskstore.BuildIdentitySHA1("download", "file", file.Path, req.OutputDir)
	// Data 中仍记录实际的目标路径，便于展示与排查。
	tdata := taskstore.DownloadData{FSID: file.FSID, Path: file.Path, MD5: file.MD5, TargetPath: outputPath, OutputDir: req.OutputDir, IsDir: false}
	taskID, attached, err := taskstore.ClaimOrCreate(context.Background(), taskstore.TaskTypeDownload, identity, "", int64(file.Size), tdata)
	if err != nil {
		return "", err
	}
	if attached {
		output.Warnf("已有下载任务正在运行: %s，使用: bdpan task status %s 查看进度", taskID, taskID)
		return "", nil
	}
	// 新创建/接管的任务，打印 task_id 便于用户后续通过命令查看
	output.Infof("任务ID: %s", taskID)

	// 4. 创建分片下载器
	d := downloader.NewChunkDownloader(file.Dlink, outputPath, cacheDir)

	// 5. 设置并发数
	if req.IsSync {
		d.SetConcurrency(1)
	} else {
		d.SetConcurrency(4)
	}

	// 6. 进度回调 + 启用 TUI
	var singleDownloaded int64
	d.SetProgressFunc(func(downloaded, _ int64) {
		singleDownloaded = downloaded
	})
	_, filename := filepath.Split(file.Path)
	d.EnableTUI(filename)

	// 7. Heartbeat 5s + cancel check
	ctx, cancel := context.WithCancel(context.Background())
	d.SetContext(ctx, cancel)
	hbTicker := time.NewTicker(5 * time.Second)
	defer hbTicker.Stop()
	go func() {
		var last int64
		for {
			select {
			case <-ctx.Done():
				return
			case <-hbTicker.C:
				cur := singleDownloaded
				delta := cur - last
				if delta < 0 {
					delta = 0
				}
				last = cur
				speed := delta / 5
				prog := 0.0
				if file.Size > 0 {
					prog = float64(cur) / float64(file.Size)
				}
				cancelReq, _ := taskstore.Heartbeat(context.Background(), taskID, taskstore.HeartbeatData{
					DownloadedBytes: cur,
					TotalBytes:      int64(file.Size),
					Progress:        prog,
					SpeedBPS:        speed,
					ETASeconds:      0,
				})
				if cancelReq {
					cancel()
				}
			}
		}
	}()

	// 8. 开始下载
	if err := d.Start(); err != nil {
		_ = taskstore.Fail(context.Background(), taskID, err.Error())
		return "", fmt.Errorf("下载失败: %w", err)
	}

	_ = taskstore.Complete(context.Background(), taskID)
	return outputPath, nil
}

package handler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/bdpan-cli/internal/model"
	"github.com/wxnacy/bdpan-cli/internal/output"
	"github.com/wxnacy/go-bdpan"
	"github.com/wxnacy/go-tools"
)

func (h *FileHandler) GetFiles(dir string, page int) ([]*model.File, error) {
	req := bdpan.NewGetFileListReq().SetDir(dir).SetLimit(h.limit).SetPage(page)
	res, err := h.fileSvc.GetFileList(h.accessToken, req)
	if err != nil {
		return nil, err
	}
	return model.NewFiles(res.List), nil
}

func (h *FileHandler) GetFilesAndSave(dir string, page int) ([]*model.File, error) {
	files, err := h.GetFiles(dir, page)
	if err != nil {
		return nil, err
	}
	for _, v := range files {
		if _, err := model.Save(v); err != nil {
			return nil, fmt.Errorf("保存文件失败: %w", err)
		}
	}
	return files, nil
}

func (h *FileHandler) GetFilesFromDBOrReal(dir string, page int) ([]*model.File, error) {
	var err error
	files, err := model.FindFilesByDir(dir, page)
	if err != nil {
		return nil, fmt.Errorf("查询文件列表失败: %w", err)
	}
	if len(files) == 0 {
		files, err = h.GetFiles(dir, page)
		if err != nil {
			return nil, err
		}
		for _, v := range files {
			if _, err := model.Save(v); err != nil {
				return nil, fmt.Errorf("保存文件失败: %w", err)
			}
		}
	}
	return files, nil
}

func (h *FileHandler) GetDirAllFiles(dir string) ([]*bdpan.FileInfo, error) {
	req := bdpan.NewGetFileListReq()
	req.Dir = dir
	totalList := []*bdpan.FileInfo{}
	fileList := []*bdpan.FileInfo{}
	page := 1
	for {
		req.SetPage(page)
		res, err := h.fileSvc.GetFileList(h.accessToken, req)
		if err != nil {
			return nil, err
		}
		fileList = res.List
		totalList = append(totalList, fileList...)

		if len(fileList) <= 0 || len(fileList) < int(req.Limit) {
			break
		}
		page++
	}
	return totalList, nil
}

// 根据地址查找文件
// 在文件目录中循环查找是否有该名称文件
func (h *FileHandler) GetFileByPath(path string) (*bdpan.FileInfo, error) {
	return h.fileSvc.GetFileByPath(h.accessToken, path)
}

func (h *FileHandler) DeleteFiles(paths ...string) (*bdpan.ManageFileRes, error) {
	return h.fileSvc.DeleteFiles(h.accessToken, paths...)
}

func (h *FileHandler) MoveFiles(dir string, paths ...string) (*bdpan.ManageFileRes, error) {
	return h.fileSvc.MoveFiles(h.accessToken, dir, paths...)
}

func (h *FileHandler) RenameFile(pathS, newName string) (*bdpan.ManageFileRes, error) {
	return h.fileSvc.RenameFiles(h.accessToken, bdpan.NewFileManager(pathS, "", newName))
}

// 批量重命名文件列表
func (h *FileHandler) BatchRenameFiles(files []*model.File) (*bdpan.ManageFileRes, error) {
	// 获取要修改的名字
	names := make([]string, 0)
	for _, file := range files {
		names = append(names, file.GetFilename())
	}

	newName, err := tools.EditTextInEditer("nvim", strings.Join(names, "\n"))
	if err != nil {
		logger.Errorf("读取修改后的名字失败: %v", err)
		return nil, err
	}
	newName = strings.Trim(newName, "\n")
	newNames := strings.Split(newName, "\n")
	if len(names) != len(newNames) {
		return nil, fmt.Errorf("名称不批量，修改失败: %s", newName)
	}

	reqManagers := make([]*bdpan.FileManager, 0)
	for i, f := range files {
		reqManagers = append(reqManagers, bdpan.NewFileManager(f.Path, "", newNames[i]))
	}
	output.Infof("开始重命名，请稍后...")
	return h.fileSvc.RenameFiles(h.accessToken, reqManagers...)
}

// 执行下载命令
//
// 参数：
// - req: 具体字段描述见 cmd/download.ga init() 中每个 cobra.Command 初始化 usage 字段
//
// 返回：
// - error: 错误信息
//
// 实现逻辑：
//
// 1. 根据路径查找文件信息
// 2. 判断是文件夹还是文件，分别调用对应方法
// 3. 如果是文件夹，调用 h.DownloadDir
// 4. 如果是文件，调用 h.DownloadFile
// 5. 输出下载结果
// 6. 意外失败，使用 logger.Errorf 写入日志，返回友好错误信息，提示 bdpan log 查看原因
func (h *FileHandler) CmdDownload(req *dto.DownloadReq) error {
	output.Infof("正在查找文件: %s", req.Path)

	// 1. 查找文件
	f, err := h.GetFileByPath(req.Path)
	if err != nil {
		return fmt.Errorf("查找文件失败: %w", err)
	}

	output.Infof("文件名: %s", f.GetFilename())
	output.Infof("文件ID: %d", f.FSID)
	output.Infof("文件大小: %s", tools.FormatSize(int64(f.Size)))

	// 2. 根据文件类型处理
	if f.IsDir() {
		// 下载文件夹
		output.Infof("开始下载文件夹...")
		outputDir, err := h.DownloadDir(f, req)
		if err != nil {
			// 处理用户取消
			if errors.Is(err, context.Canceled) {
				output.Errorf("下载已取消")
				return nil
			}
			// 记录详细错误到日志，返回友好提示
			logger.Errorf("下载文件夹失败: %v", err)
			return fmt.Errorf("网络原因下载失败，请重试，具体报错请通过 bdpan log 命令查看")
		}
		if outputDir != "" {
			output.Successf("文件夹下载完成: %s", outputDir)
		}
	} else {
		// 下载单个文件
		output.Infof("开始下载文件...")
		outputPath, err := h.DownloadFile(f, req)
		if err != nil {
			// 处理用户取消
			if errors.Is(err, context.Canceled) {
				output.Errorf("下载已取消")
				return nil
			}
			// 记录详细错误到日志，返回友好提示
			logger.Errorf("下载文件失败: %v", err)
			return fmt.Errorf("网络原因下载失败，请重试，具体报错请通过 bdpan log 命令查看")
		}
		if outputPath != "" {
			output.Successf("文件下载完成: %s", outputPath)
		}
	}

	return nil
}

func (h *FileHandler) CmdDelete(req *dto.DeleteReq) error {
	var info *bdpan.FileInfo
	var err error
	if req.FSID > 0 {
		output.Infof("通过 FSID 查询文件")
		info, err = h.fileSvc.GetFileInfo(h.accessToken, req.FSID)
	} else {
		output.Infof("通过 Path 查询文件")
		info, err = h.GetFileByPath(req.Path)
	}
	if err != nil {
		output.Errorf("找不到文件")
		return nil
	}
	if info.IsDir() {
		if !req.Yes {
			var confirm bool
			err = huh.NewConfirm().
				Title("目标是个目录，是否确认删除").
				Affirmative("Yes!").
				Negative("No.").
				Value(&confirm).WithTheme(huh.ThemeCatppuccin()).Run()
			if err != nil {
				return nil
			}
			if !confirm {
				output.Warnf("取消删除")
				return nil
			}
		}
	}
	path := info.Path
	res, err := h.fileSvc.DeleteFiles(h.accessToken, path)
	if err != nil {
		return err
	}
	output.Successf("删除文件: %s 成功", path)
	if res.Taskid > 0 {
		logger.Infof("异步删除，任务 ID: %d", res.Taskid)
	}
	return nil
}

func (h *FileHandler) CmdRefresh(req *dto.RefreshReq) error {
	// model.GetDB().AutoMigrate(&model.File{})
	path := FormatPath(req.Path)

	// 刷新目标目录
	if req.IsSync {
		if err := h.refreshFiles(path); err != nil {
			return fmt.Errorf("刷新目录失败: %w", err)
		}
		for {
			// 获取需要刷新的目录逐级刷新
			infos, err := model.FindNeedRefreshFiles(path)
			if err != nil {
				return fmt.Errorf("查找待刷新文件失败: %w", err)
			}
			if len(infos) == 0 {
				break
			}
			logger.Debugf("Refresh %s dir count: %d", path, len(infos))
			total := len(infos)
			for i, f := range infos {
				begin := time.Now()
				if err := h.refreshFiles(f.Path); err != nil {
					return fmt.Errorf("刷新目录 %s 失败: %w", f.Path, err)
				}
				f.IsRefresh = 1
				if err := f.Save(); err != nil {
					return fmt.Errorf("保存文件状态失败: %w", err)
				}
				timeUsed := time.Since(begin)
				logger.Debugf("[%d/%d]Saved path: %s time used: %v", i, total, f.Path, timeUsed)
			}
		}
	}

	output.Infof("开始刷新目录数据大小")
	curDir, err := model.FindFirstByPath(req.Path)
	if err != nil {
		return fmt.Errorf("查找路径 %s 失败: %w", req.Path, err)
	}
	if err := h.refreshDirSize(curDir); err != nil {
		return fmt.Errorf("刷新目录大小失败: %w", err)
	}
	refreshDirs, err := model.FindFilesPrefixPath(path, true)
	if err != nil {
		return fmt.Errorf("查找子目录失败: %w", err)
	}
	for _, dir := range refreshDirs {
		if err := h.refreshDirSize(dir); err != nil {
			return fmt.Errorf("刷新目录 %s 大小失败: %w", dir.Path, err)
		}
	}

	return nil
}

func (h *FileHandler) refreshFiles(path string) error {
	if path == "/" {
		if err := model.NewRootFile().Resave(); err != nil {
			return fmt.Errorf("保存根目录失败: %w", err)
		}
	}
	files, err := h.GetDirAllFiles(path)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := model.NewFile(f).Resave(); err != nil {
			return fmt.Errorf("保存文件 %s 失败: %w", f.Path, err)
		}
	}
	return nil
}

func (h *FileHandler) refreshDirSize(dir *model.File) error {
	dPath := FormatPath(dir.Path)
	subFiles, err := model.FindFilesPrefixPath(dPath, false)
	if err != nil {
		return fmt.Errorf("查找子文件失败: %w", err)
	}
	size := 0
	for _, sf := range subFiles {
		size += sf.Size
	}
	dir.Size = size
	if err := dir.Save(); err != nil {
		return fmt.Errorf("保存目录大小失败: %w", err)
	}
	logger.Debugf("Path: %s Size: %s", dPath, tools.FormatSize(int64(size)))
	return nil
}

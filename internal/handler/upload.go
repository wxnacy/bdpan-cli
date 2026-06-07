package handler

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/bdpan-cli/internal/model"
	"github.com/wxnacy/bdpan-cli/internal/output"
	"github.com/wxnacy/bdpan-cli/pkg/bdtools"
	"github.com/wxnacy/go-bdpan"
	gotasker "github.com/wxnacy/go-tasker"
	"github.com/wxnacy/go-tools"
)

// 上传文件夹
func (h *FileHandler) UploadDir(req *dto.UploadReq, fromDir, toDir string) error {
	output.Infof("上传文件夹 %s => %s", fromDir, toDir)
	req.IsRewrite = true

	begin := time.Now()
	existFiles, err := h.fileSvc.GetDirAllFiles(h.accessToken, toDir)
	if err != nil && err.Error() != bdpan.ErrFilenameNotFound.Error() {
		return err
	}
	logger.Infof("获取已存在文件耗时: %v", time.Since(begin))
	fsids := make([]uint64, 0)
	for _, f := range existFiles {
		fsids = append(fsids, f.FSID)
	}

	begin = time.Now()
	allBatchFiles, err := h.fileSvc.BatchGetFileInfos(h.accessToken, fsids)
	if err != nil {
		return err
	}
	logger.Infof("获取已存在文件详情耗时: %v", time.Since(begin))
	output.Infof("当前目录已存在文件数量: %d", len(allBatchFiles))

	// 将批量获取到的文件信息更新到 existFileMap 中
	existFileMap := make(map[string]*bdpan.FileInfo, 0)
	for _, f := range allBatchFiles {
		existFileMap[f.Path] = f
	}

	fromPaths := make([]any, 0)
	err = filepath.Walk(fromDir,
		func(pathStr string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			// 不处理文件夹
			if info.IsDir() {
				return nil
			}
			fromPaths = append(fromPaths, pathStr)
			return nil
		})
	if err != nil {
		return err
	}

	tools.ExecLoop(fromPaths, len(fromPaths), func(total, index int, item any) error {
		fromPath := item.(string)
		// logger.Printf("[%4d/%d] %s", index, total, fromPath)
		toPath := path.Join(toDir, strings.ReplaceAll(fromPath, fromDir, ""))
		toFile := existFileMap[toPath]
		return h.UploadFile(
			req,
			fromPath,
			toPath,
			toFile,
			false,
			tools.Printf(logger.Infof),
		)
	},
		tools.Printf(logger.Infof),
		gotasker.NewBubblesProgressBar(),
	)

	return nil
}

// 上传文件
// 上传之前查看上传记录
//
//	如果有记录直接对比两次文件的远程 md5 是否相同
//	如果没有记录，则需要对比本地和远程记录，较慢
//
// req.IsRewrite = true 时，直接执行覆盖上传
// req.IsRewrite = false 时
//
//	如果本地文件和远程文件md5相同，打印信息直接返回
//	如果本地文件和远程文件md5不相同，则询问是否覆盖
//
// 上传成功后需要保存上传记录
func (h *FileHandler) UploadFile(
	req *dto.UploadReq,
	fromPath, toPath string,
	toFile *bdpan.FileInfo,
	printFile bool,
	args ...any,
) error {
	uPrintf := output.Infof
	for _, arg := range args {
		switch val := arg.(type) {
		case tools.Printf:
			uPrintf = val
		}
	}

	uPrintf("上传文件 %s => %s", fromPath, toPath)
	fileMD5, err := tools.Md5File(fromPath)
	if err != nil {
		return err
	}
	logger.Infof("File MD5: %s", fileMD5)
	if toFile != nil {
		// 查找上传记录，直接比对 md5
		logger.Infof("通过文件 md5 查找上传记录: %s", fileMD5)
		existHistory, histErr := model.FindUploadHistoryByLocalMD5(fileMD5)
		if histErr != nil {
			// 查找失败不影响上传流程，继续检查远程 MD5
			logger.Infof("查找上传记录失败: %v", histErr)
		}
		if existHistory == nil {
			// 如果没有上传记录直接获取远程 md5 和本地进行对比
			logger.Infof("通过文件地址获取 md5: %s", toFile.Dlink)
			remoteMD5, err := h.fileSvc.GetFileContentMD5(toFile)
			if err != nil {
				return err
			}
			logger.Infof("Remote File MD5: %s", remoteMD5)
			if fileMD5 == remoteMD5 {
				uPrintf("文件已存在: %s", toPath)
				return nil
			}
		} else {
			// 有上传记录使用两个远程对比
			logger.Infof("获取到上次上传记录 FSID: %d md5: %s", existHistory.FSID, existHistory.MD5)
			if existHistory.MD5 == toFile.MD5 {
				uPrintf("文件已存在: %s", toPath)
				return nil
			}

		}

		if !req.IsRewrite {
			var confirm bool
			err = huh.NewConfirm().
				Title("文件已存在，是否覆盖？").
				Affirmative("Yes!").
				Negative("No.").
				Value(&confirm).WithTheme(huh.ThemeCatppuccin()).Run()
			if err != nil {
				return err
			}
			if !confirm {
				uPrintf("取消上传: %s", toPath)
				return nil
			}
			req.IsRewrite = true
		}
	}
	createFileRes, err := h.fileSvc.UploadFile(
		h.accessToken,
		fromPath,
		toPath,
		gotasker.NewBubblesProgressBar(),
		bdtools.Printf(logger.Infof),
		bdtools.IsRewrite(req.IsRewrite),
	)
	if err != nil {
		return err
	}
	uPrintf("上传文件成功")
	// 保存上传记录
	saveHistory := &model.UploadHistory{
		FSID:           createFileRes.FSID,
		Path:           createFileRes.Path,
		Size:           createFileRes.Size,
		Category:       createFileRes.Category,
		ServerFilename: createFileRes.ServerFilename,
		MD5:            createFileRes.Md5,
		LocalMD5:       fileMD5,
		CTime:          createFileRes.Ctime,
		MTime:          createFileRes.Mtime,
	}
	saveHistory.Init()
	if _, err := model.Save(saveHistory); err != nil {
		logger.Errorf("保存上传记录失败: %v", err)
	}

	if printFile {
		file, err := h.fileSvc.GetFileInfo(h.accessToken, createFileRes.FSID)
		if err != nil {
			return err
		}
		bdtools.PrintFileInfo(file)
	}
	return nil
}

func (h *FileHandler) CmdUpload(req *dto.UploadReq) error {
	fromPath := req.Local
	toPath := req.Path
	if tools.FileExists(fromPath) {
		// 上传文件
		toFile, _ := h.fileSvc.GetFileByPath(h.accessToken, toPath)
		return h.UploadFile(req, fromPath, toPath, toFile, true)
	} else if tools.DirExists(fromPath) {
		// 上传文件夹
		return h.UploadDir(req, fromPath, toPath)
	} else {
		return fmt.Errorf("文件不存在: %s", fromPath)
	}
}

func (h *FileHandler) CmdBackup(req *dto.BackupReq) error {
	fromDir := req.Local
	if !tools.FileExists(fromDir) && !tools.DirExists(fromDir) {
		return fmt.Errorf("本地文件夹不存在: %s", fromDir)
	}
	if tools.FileExists(fromDir) {
		return errors.New("文件上传请直接调用 upload 命令")
	}

	backupName := time.Now().Format("2006-01-02-150405")
	backupDir := path.Join(req.Path, "Backups", backupName)
	uploadReq := dto.NewUploadReq()
	uploadReq.IsRewrite = true
	err := h.UploadDir(uploadReq, fromDir, backupDir)
	if err != nil {
		return err
	}
	output.Successf("%s 已经成功备份到 %s 中", fromDir, backupDir)
	return nil
}

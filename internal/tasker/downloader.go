package tasker

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wxnacy/bdpan-cli/internal/api"
	"github.com/wxnacy/bdpan-cli/internal/common"
	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/dler/godler"
	"github.com/wxnacy/go-bdpan"
	"github.com/wxnacy/go-tools"
)

// DownloadFile 下载文件到本地路径。
// 若构建任务或准备目录失败，返回 error 而非 panic。
func DownloadFile(f *bdpan.FileInfo, path string) error {
	begin := time.Now()
	tasker := NewDownloadTasker(f, path)
	if err := tasker.BuildTasks(); err != nil {
		return err
	}
	if err := tasker.BeforeRun(); err != nil {
		return err
	}
	tasker.Run(tasker.RunTask)
	tasker.AfterRun()
	out := fmt.Sprintf("下载完成，耗时：%v", time.Since(begin))
	fmt.Println(out)
	return nil
}

type DownloadTaskInfo struct {
	// From string
	FSID uint64
	To   string
}

type DownloadTasker struct {
	*godler.Tasker
	// 迁移的地址
	File  *bdpan.FileInfo
	To    string
	Token string
}

func NewDownloadTasker(f *bdpan.FileInfo, path string) *DownloadTasker {
	t := DownloadTasker{Tasker: godler.NewTasker(godler.NewTaskerConfig())}
	t.File = f
	t.To = path
	t.Token = config.GetAccessToken()
	return &t
}

func (m *DownloadTasker) AfterRun() error {
	return nil
}

// BuildTasks 构建下载任务列表。
// 若获取文件列表失败，返回 error 而非 panic。
func (m *DownloadTasker) BuildTasks() error {
	token := config.GetAccessToken()
	if m.File.IsDir() {
		files, err := api.GetAllFileList(token, m.File.Path)
		if err != nil {
			return fmt.Errorf("获取文件列表失败: %w", err)
		}
		fmt.Printf("找到文件个数: %d\n", len(files))
		for _, f := range files {
			to := filepath.Join(m.To, f.GetFilename())
			info := DownloadTaskInfo{FSID: f.FSID, To: to}
			m.AddTask(&godler.Task{Info: info})
		}
	}
	return nil
}

func (m DownloadTasker) RunTask(task *godler.Task) error {
	info := task.Info.(DownloadTaskInfo)
	if tools.FileExists(info.To) {
		return nil
	}
	f, err := api.GetFileInfo(m.Token, info.FSID)
	if err != nil {
		return err
	}
	return common.DownloadFile(f.Dlink, info.To)
}

// BeforeRun 准备下载目录。
// 若创建目录失败，返回 error 而非 panic。
func (m *DownloadTasker) BeforeRun() error {
	if m.File.IsDir() {
		err := os.MkdirAll(m.To, 0o755)
		if err != nil {
			return fmt.Errorf("创建目录失败: %w", err)
		}
	}
	return nil
}

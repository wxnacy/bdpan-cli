package cmd

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/nxadm/tail"
	"github.com/spf13/cobra"
	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/output"
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Tail log file",
	Run: func(cmd *cobra.Command, args []string) {
		logFile, err := config.GetLogFile()
		if err != nil {
			handleCmdErr(err)
			return
		}
		if logFile == "" {
			output.Warnf("日志文件未配置")
			return
		}

		file, err := os.Open(logFile)
		if err != nil {
			output.Errorf("读取日志文件失败: %s", err)
			return
		}

		const linesToTail = 10
		info, err := file.Stat()
		if err != nil {
			output.Errorf("读取日志文件失败: %s", err)
			_ = file.Close()
			return
		}

		size := info.Size()
		seekOffset := size
		var initialOutput []byte
		if size > 0 {
			const chunkSize int64 = 4096
			var buffer []byte
			linesFound := 0
			pos := size
			for pos > 0 && linesFound <= linesToTail {
				readSize := chunkSize
				if pos < chunkSize {
					readSize = pos
				}
				pos -= readSize
				chunk := make([]byte, readSize)
				if _, err := file.ReadAt(chunk, pos); err != nil && err != io.EOF {
					output.Errorf("读取日志文件失败: %s", err)
					_ = file.Close()
					return
				}
				buffer = append(chunk, buffer...)
				linesFound += bytes.Count(chunk, []byte{'\n'})
			}

			if len(buffer) == 0 {
				initialOutput = nil
			} else {
				startIdx := 0
				if linesFound > linesToTail {
					skip := linesFound - linesToTail
					for skip > 0 {
						next := bytes.IndexByte(buffer[startIdx:], '\n')
						if next == -1 {
							startIdx = len(buffer)
							break
						}
						startIdx += next + 1
						skip--
					}
				}
				seekOffset = size
				initialOutput = buffer[startIdx:]
			}
		}

		if err := file.Close(); err != nil {
			output.Errorf("关闭日志文件失败: %s", err)
			return
		}

		if len(initialOutput) > 0 {
			fmt.Print(string(initialOutput))
		}

		t, err := tail.TailFile(logFile, tail.Config{
			Follow:   true,
			ReOpen:   true,
			Location: &tail.SeekInfo{Offset: seekOffset, Whence: io.SeekStart},
		})
		if err != nil {
			output.Errorf("追踪日志文件失败: %s", err)
			return
		}

		for line := range t.Lines {
			fmt.Println(line.Text)
		}
	},
}

func init() {
	rootCmd.AddCommand(logCmd)
}

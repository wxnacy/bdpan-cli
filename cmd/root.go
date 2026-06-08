/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/wxnacy/bdpan-cli/cmd/initial"
	"github.com/wxnacy/bdpan-cli/internal/config"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/handler"
	"github.com/wxnacy/bdpan-cli/internal/logger"
	"github.com/wxnacy/bdpan-cli/internal/output"
	"github.com/wxnacy/bdpan-cli/internal/terminal"
	"github.com/wxnacy/go-bdpan"
	"github.com/wxnacy/go-tools"
)

var (
	globalReq = dto.NewGlobalReq()
	Log       = bdpan.GetLogger()
	startTime time.Time
)

func GetGlobalReq() *dto.GlobalReq {
	return globalReq
}

func GetRootCmd() *cobra.Command {
	return rootCmd
}

func GetFileHandler() *handler.FileHandler {
	return handler.GetFileHandler()
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "bdpan",
	Short:   "百度网盘命令行工具",
	Long:    ``,
	Version: Version,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		startTime = time.Now()
		req, err := handler.GetRequest()
		if err != nil {
			return err
		}
		req.GlobalReq = *globalReq
		// 初始化应用
		if err := initial.InitApp(); err != nil {
			return fmt.Errorf("应用初始化失败: %w", err)
		}
		// --verbose 参数控制日志级别（per D-08）
		if globalReq.IsVerbose {
			logger.SetLogLevel(logrus.DebugLevel)
		}
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		duration := time.Since(startTime)
		logger.Infof("命令执行耗时: %v\n", duration)
	},
	Run: func(cmd *cobra.Command, args []string) {
		// 检查是否登录
		if !tools.ArrayContainsString([]string{
			"login",
			"log",
			"config",
			"logout",
		}, cmd.Use) {
			access, err := config.GetAccess()
			if err != nil {
				output.Warnf("请先登录: bdpan login")
				return
			}
			if err != nil || access.IsExpired() {
				output.Warnf("登录过期，请重新登录: bdpan login")
				return
			}
		}
		req := GetGlobalReq()
		path := req.Path
		if len(args) > 0 {
			path = args[0]
		}
		// 交互式模式下停止终端日志输出，避免破坏 TUI 界面（per D-10）
		logger.SetFileOnly()
		output.SetInteractiveMode(true)
		handleCmdErr(terminal.NewTerminal(path).Run())
	},
}

var ErrQuit = errors.New("quit bdpan")

// handleCmdErr 统一处理命令错误。
// 正常退出信号（^D/^C/ErrQuit）输出 GoodBye 并以 0 退出。
// 错误场景：输出用户友好信息，记录详细错误到日志，以 1 退出。
func handleCmdErr(err error) {
	if err != nil {
		if err.Error() == "^D" ||
			err.Error() == "^C" ||
			err == ErrQuit {
			fmt.Println("GoodBye")
			os.Exit(0)
		}
		output.Errorf("命令执行失败: %v", err)
		output.Infof("详情请查看日志: bdpan log")
		logger.Errorf("命令执行失败: %v", err)
		os.Exit(1)
	}
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// 全局参数
	defaultConfig, _ := config.GetDefaultConfigPath()
	rootCmd.PersistentFlags().BoolVarP(&globalReq.IsVerbose, "verbose", "V", false, "打印赘余信息")
	rootCmd.PersistentFlags().StringVarP(&globalReq.Config, "config", "c", defaultConfig, "指定配置文件地址")

	// root 参数
	// rootCmd.PersistentFlags().StringVarP(&bdpanCommand.Path, "path", "p", "/", "直接查看文件")
	rootCmd.PersistentFlags().StringVarP(&globalReq.Path, "path", "p", "/", "网盘文件地址")
	// rootCmd.PersistentFlags().IntVarP(&rootCommand.Limit, "limit", "l", 10, "查询数目")
	// 运行前全局命令
	cobra.OnInitialize(func() {
		if globalReq.IsVerbose {
			// 设置项目 logger 级别
			logger.SetLogLevel(logrus.DebugLevel)
			// 设置 go-bdpan SDK logger 级别
			bdpan.SetLogLevel(logrus.DebugLevel)
		}
	})
}

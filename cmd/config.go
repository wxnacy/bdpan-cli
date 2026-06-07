package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/wxnacy/bdpan-cli/internal/config"
	"gopkg.in/yaml.v3"
)

// configCmd 以 YAML 格式打印当前配置
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "以 YAML 格式打印当前配置",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Get()
		if err != nil {
			handleCmdErr(err)
			return
		}
		b, err := yaml.Marshal(cfg)
		if err != nil {
			handleCmdErr(fmt.Errorf("序列化配置失败: %w", err))
			return
		}
		fmt.Print(string(b))
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}

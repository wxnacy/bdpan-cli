/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/handler"
)

func init() {
	req := dto.NewLogoutReq()
	var cmd = &cobra.Command{
		Use:                   "logout",
		Short:                 "登出当前账号，清除本地登录状态",
		DisableFlagsInUseLine: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return handler.GetAuthHandler().CmdLogout(req)
		},
	}

	cmd.Flags().BoolVarP(&req.Yes, "yes", "y", false, "跳过确认提示")
	cmd.Flags().BoolVar(&req.KeepCredential, "keep-credential", true, "保留应用凭证")
	rootCmd.AddCommand(cmd)
}

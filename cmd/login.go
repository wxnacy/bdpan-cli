package cmd

import (
	"github.com/spf13/cobra"
	"github.com/wxnacy/bdpan-cli/internal/dto"
	"github.com/wxnacy/bdpan-cli/internal/handler"
)

// loginReq 包级变量，用于绑定 --width 参数
var loginReq = dto.NewLoginReq()

// loginCmd represents the login command
var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "登录网盘",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		loginReq.GlobalReq = *GetGlobalReq()
		err := handler.GetAuthHandler().CmdLogin(loginReq)
		handleCmdErr(err)
	},
}

func init() {
	loginCmd.Flags().IntVarP(&loginReq.Width, "width", "w", 0, "二维码显示宽度（列数），0 表示自动检测")
	rootCmd.AddCommand(loginCmd)
}

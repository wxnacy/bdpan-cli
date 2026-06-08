package dto

func NewLoginReq() *LoginReq {
	return &LoginReq{}
}

type LoginReq struct {
	GlobalReq
	Width int // 二维码显示宽度（列数），0 表示自动检测
}

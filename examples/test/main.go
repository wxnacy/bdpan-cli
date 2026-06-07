package main

import (
	"fmt"

	"github.com/wxnacy/bdpan-cli/internal/config"
)

func main() {
	config.Init("config.yml")
	fmt.Printf("config %#v\n", config.Show())
	cfg, err := config.Get()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(cfg.App.Name)
	fmt.Println(cfg.DataDir)
}

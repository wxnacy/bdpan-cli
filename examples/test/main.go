package main

import (
	"fmt"

	"github.com/wxnacy/bdpan-cli/internal/config"
)

func main() {
	config.Init("config.yml")
	fmt.Printf("config %#v\n", config.Show())
	fmt.Println(config.Get().App.Name)
	fmt.Println(config.Get().DataDir)
}

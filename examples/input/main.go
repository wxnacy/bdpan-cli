package main

import "github.com/charmbracelet/huh"

type User struct {
	ID   int
	Name string
}

func main() {
	var name string
	huh.NewInput().Title("标题").Value(&name).Suggestions([]string{"fmt.Println", "fmt.Stringf"}).Run()
}

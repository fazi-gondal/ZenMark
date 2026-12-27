package main

import (
	"log"

	"github.com/egoist/mygo"

	"zenmark/internal/app"
)

func main() {
	a := app.New()
	mygo.App.WhenReady(func() {
		a.OpenWindow()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

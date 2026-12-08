package main

import (
	"log"

	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/view"
)

func main() {
	a := app.New()
	defer a.Close()
	if err := view.Run(a); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"log"

	"github.com/iampierrot/androidctl/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

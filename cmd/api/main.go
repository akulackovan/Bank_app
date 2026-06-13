package main

import (
	"bank_app/internal/app"
	"bank_app/internal/config"
)

func main() {

	config.LoadConfig()

	app.Run()
}

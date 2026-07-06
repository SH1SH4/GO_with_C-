package main

import (
	"GO_with_C++/internal/app"
	"GO_with_C++/pkg/config"
)

func main() {
	// if err := godotenv.Load(); err != nil {
	// 	log.Print("Error loading .env file: %v", err)
	// }
	cfg, err := config.NewConfig()
	if err != nil {
		panic(err)
	}
	app.Run(cfg)
}

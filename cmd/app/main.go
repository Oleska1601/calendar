package main

import (
	"calendar/config"
	"calendar/internal/app"
	"log"
)

// @title           Calendar
// @version         1.0
// @description     Calendar server for process events
// @termsOfService  http://swagger.io/terms/

// @host      localhost:8081
// @BasePath  /
func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("config error:%v", err)
	}
	app.Run(cfg)

}

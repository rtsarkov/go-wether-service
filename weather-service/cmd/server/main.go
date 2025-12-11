package main

import (
	"fmt"
	"sync"

	"github.com/rtsarkov/go-wether-service/internal/app"
	"github.com/rtsarkov/go-wether-service/pkg/config"
)

func main() {
	// Конфиг
	c, err := config.InitConfig(".env")
	if err != nil {
		panic(err)
	}

	// Инициализация приложения
	app := app.NewApp(&c)

	// Cтарт сервера
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		fmt.Println("starting server on port " + c.HTTP.Port)
		if err := app.HttpServer.Start(); err != nil {
			panic(err)
		}
	}()

	// Cтарт шедулера
	go func() {
		defer wg.Done()
		fmt.Println("Starting jobs")
		app.Scheduler.Start()
	}()

	wg.Wait()

	// Завершение работы приложения
	app.Shutdown()
}

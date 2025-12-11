package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/rtsarkov/weather-subscribe/config"
	"github.com/rtsarkov/weather-subscribe/internal/http"
	"github.com/rtsarkov/weather-subscribe/pgk/httpserver"
)

func main() {
	config, err := config.InitConfig(".env")
	if err != nil {
		panic(err)
	}

	r := http.NewRouter()
	httpServer := httpserver.New(r, config.HTTP)

	scheduler, err := gocron.NewScheduler()
	if err != nil {
		panic(err)
	}
	scheduler.Start()

	scheduler.NewJob(
		gocron.DurationJob(5*time.Second),
		gocron.NewTask(func() {
			fmt.Println("Iam job")
		}),
	)

	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := httpServer.Start(); err != nil {
			panic(err)
		}
	}()
	log.Println("Server startet")

	wg.Wait()

}

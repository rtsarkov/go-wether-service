package app

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rtsarkov/go-wether-service/internal/city/cache"
	cityRepo "github.com/rtsarkov/go-wether-service/internal/city/repository"
	"github.com/rtsarkov/go-wether-service/internal/router"
	"github.com/rtsarkov/go-wether-service/internal/scheduler"
	weatherRepo "github.com/rtsarkov/go-wether-service/internal/weather/city/repository"
	"github.com/rtsarkov/go-wether-service/pkg/config"
	"github.com/rtsarkov/go-wether-service/pkg/database"
	"github.com/rtsarkov/go-wether-service/pkg/httpserver"
	kafka "github.com/rtsarkov/go-wether-service/pkg/kafka/producer"
	"github.com/rtsarkov/go-wether-service/pkg/logger"
	"github.com/rtsarkov/go-wether-service/pkg/redis"
)

type App struct {
	Config     config.Config
	Weather    *Weather
	DB         database.Postgres
	Redis      *redis.RedisConnector
	Router     http.Handler
	HttpServer *httpserver.Server
	Scheduler  *scheduler.Scheduler
}
type reposCollection struct {
	cityRepo    cityRepo.Repository
	weatherRepo weatherRepo.Repository
}
type CacheCollection struct {
	CityCache cache.Cache
}

func NewApp(config *config.Config) *App {
	app := &App{
		Config: *config,
	}
	app.InitDatabase()
	app.InitRedis()

	city := NewCity(app.DB.DB, app.Redis.Client)
	weather := NewWeather(app.DB.DB, city)
	app.Weather = weather
	router := router.NewWeatherRouter(weather.Handler)

	// Инициализация логгера
	logger.InitZapLogger(config.Logger, config.App.Env)

	app.HttpServer = httpserver.New(router, config.HTTP)

	reposCollection := &reposCollection{
		cityRepo:    city.Repository,
		weatherRepo: weather.Repository,
	}

	producer := kafka.NewProducer(config.Kafka.Producer)

	// Инициализация планировщика
	app.Scheduler = initScheduler(app.DB.DB, reposCollection, *producer)
	return app
}

func (a *App) loadRepos() *reposCollection {
	cityRepo := cityRepo.NewPostgresCityRepository(a.DB.DB)
	weatherRepo := weatherRepo.NewPostgresRepository(a.DB.DB)

	return &reposCollection{
		cityRepo:    cityRepo,
		weatherRepo: weatherRepo,
	}
}

func (a *App) InitDatabase() {
	database := database.NewPostgres()
	database.Connection(a.Config.Database)
	a.DB = *database
}

func (a *App) InitRedis() {
	a.Redis = redis.NewRedisConnector(a.Config.Redis)
	err := a.Redis.Connection()
	if err != nil {
		logger.Log.Error("Failed to connect to Redis")
	}
}

func (a *App) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	<-sig
	logger.Log.Info("Shutdown signal received")
	a.DB.Close()
	logger.Log.Info("Database connection closed")
	a.HttpServer.Server.Shutdown(ctx)
	logger.Log.Info("HTTP server shutdown complete")
	logger.Log.Info("Application shutdown complete")
}

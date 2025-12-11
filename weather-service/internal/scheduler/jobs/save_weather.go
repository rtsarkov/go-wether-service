package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jackc/pgx/v5"
	cityRepo "github.com/rtsarkov/go-wether-service/internal/city/repository"
	"github.com/rtsarkov/go-wether-service/internal/client/http/open_meteo"
	weatherRepo "github.com/rtsarkov/go-wether-service/internal/weather/city/repository"
	kafkaProducer "github.com/rtsarkov/go-wether-service/pkg/kafka/producer"
	"github.com/rtsarkov/go-wether-service/pkg/logger"
	"github.com/segmentio/kafka-go"
)

const (
	timeUpdate    = time.Second * 10
	serverTimeout = time.Second * 10
)

type SaveWeatherJob struct {
	scheduler   gocron.Scheduler
	conn        *pgx.Conn
	cityRepo    cityRepo.Repository
	weatherRepo weatherRepo.Repository
	producer    kafkaProducer.Producer
}

func NewSaveWeatherJob(
	scheduler gocron.Scheduler,
	conn *pgx.Conn,
	cityRepo cityRepo.Repository,
	weatherRepo weatherRepo.Repository,
	producer kafkaProducer.Producer,
) *SaveWeatherJob {
	return &SaveWeatherJob{
		scheduler:   scheduler,
		conn:        conn,
		cityRepo:    cityRepo,
		weatherRepo: weatherRepo,
		producer:    producer,
	}
}

func (job *SaveWeatherJob) Run(ctx context.Context) ([]gocron.Job, error) {
	httpClient := &http.Client{
		Timeout: serverTimeout,
	}

	openMeteoClient := open_meteo.NewClient(httpClient)
	j, err := job.scheduler.NewJob(
		gocron.DurationJob(
			timeUpdate,
		),
		gocron.NewTask(
			func() {
				cities, err := job.cityRepo.GetAll()
				if err != nil {
					logger.Log.Error("Error get city from repository", err.Error())
					return
				}
				for _, city := range cities {
					openMetRes, err := openMeteoClient.GetTemperature(city.Latitude, city.Longitude)
					if err != nil {
						logger.Log.Error("Error getting temperature from open weather", err)
						return
					}

					timestamp, err := time.Parse("2006-01-02T15:04", openMetRes.Current.Time)
					if err != nil {
						logger.Log.Error("Error parse date", err.Error())
						return
					}
					err = job.weatherRepo.InsertCityWeather(city.Name, openMetRes.Current.Temperature2m, timestamp)

					if err != nil {
						logger.Log.Error("Error inserting to weather repository", err.Error())
						return
					}

					go func() {
						w := struct {
							City        string    `json:"city"`
							Temperature float64   `json:"temperature"`
							Time        time.Time `json:"time"`
						}{
							City:        city.Name,
							Temperature: openMetRes.Current.Temperature2m,
							Time:        timestamp,
						}

						data, err := json.Marshal(w)
						if err != nil {
							logger.Log.Error("Error marshaling weather data", err.Error())
							return
						}

						err = job.producer.WriteMessages(ctx, kafka.Message{
							Key:   []byte(city.Name),
							Value: data,
						})
						if err != nil {
							logger.Log.Error("Error writing message to kafka", err.Error())
						}
					}()
					logger.Log.Info(fmt.Sprintf("%v updated data for city: %s", time.Now(), city.Name))
				}
			},
		),
	)
	if err != nil {
		return nil, err
	}

	return []gocron.Job{j}, nil
}

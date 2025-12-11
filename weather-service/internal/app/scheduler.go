package app

import (
	"context"

	"github.com/go-co-op/gocron/v2"
	"github.com/jackc/pgx/v5"
	"github.com/rtsarkov/go-wether-service/internal/scheduler"
	"github.com/rtsarkov/go-wether-service/internal/scheduler/jobs"
	kafka "github.com/rtsarkov/go-wether-service/pkg/kafka/producer"
)

func initScheduler(db *pgx.Conn, reposCollection *reposCollection, producer kafka.Producer) *scheduler.Scheduler {
	scheduler := scheduler.NewScheduler()
	runJobs(scheduler.Scheduler, db, reposCollection, producer)

	return scheduler
}

func runJobs(sc gocron.Scheduler, conn *pgx.Conn, reposCollection *reposCollection, producer kafka.Producer) {
	ctx := context.Background()
	jobs.NewSaveWeatherJob(sc, conn, reposCollection.cityRepo, reposCollection.weatherRepo, producer).Run(ctx)
}

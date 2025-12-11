package jobs

import "github.com/go-co-op/gocron/v2"

type Job interface {
	Run() ([]gocron.Job, error)
}

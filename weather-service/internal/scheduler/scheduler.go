package scheduler

import (
	"github.com/go-co-op/gocron/v2"
)

type Scheduler struct {
	Scheduler gocron.Scheduler
}

func NewScheduler() *Scheduler {
	sc, err := gocron.NewScheduler()
	if err != nil {
		panic(err)
	}
	return &Scheduler{
		Scheduler: sc,
	}
}

func (s *Scheduler) Start() {
	s.Scheduler.Start()
}

// Package cron runs lightweight background maintenance: it materialises the
// daily net-worth snapshot, fires due recurring transactions, and refreshes
// market prices. It uses a plain goroutine timer rather than an external cron
// dependency, which is sufficient for a single-instance home deployment.
package cron

import (
	"log"
	"time"

	"gorm.io/gorm"

	"moneynote/internal/price"
	"moneynote/internal/service"
)

// Scheduler owns the background maintenance loop.
type Scheduler struct {
	db   *gorm.DB
	base string
}

// New constructs a Scheduler.
func New(db *gorm.DB, base string) *Scheduler {
	return &Scheduler{db: db, base: base}
}

// Start runs the jobs once immediately, then once per day shortly after
// midnight. It returns immediately; the loop runs in its own goroutine.
func (s *Scheduler) Start() {
	go func() {
		s.runDaily()
		for {
			time.Sleep(durationUntilNextRun())
			s.runDaily()
		}
	}()
}

func (s *Scheduler) runDaily() {
	today := time.Now().Format("2006-01-02")
	if n, err := service.RunDueRecurring(s.db, s.base, today); err != nil {
		log.Printf("cron: recurring failed: %v", err)
	} else if n > 0 {
		log.Printf("cron: generated %d recurring transaction(s)", n)
	}
	if err := price.RefreshAll(s.db, s.base); err != nil {
		log.Printf("cron: price refresh failed: %v", err)
	}
	if _, err := service.SnapshotNetWorth(s.db, s.base, today); err != nil {
		log.Printf("cron: snapshot failed: %v", err)
	}
}

// durationUntilNextRun returns the time until 00:10 tomorrow.
func durationUntilNextRun() time.Duration {
	now := time.Now()
	next := time.Date(now.Year(), now.Month(), now.Day(), 0, 10, 0, 0, now.Location()).
		AddDate(0, 0, 1)
	return time.Until(next)
}

// Cron scheduler for PicoClaw
// Adds scheduled task execution similar to OpenClaw

package automation

import (
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// Job represents a scheduled task
type Job struct {
	Name      string
	Schedule  string // cron expression
	Command   string
	Channel   string
	Message   string
	Enabled   bool
	LastRun   time.Time
	RunCount  int
}

// Scheduler manages cron jobs
type Scheduler struct {
	cron        *cron.Cron
	jobs        map[string]*Job
	mu          sync.RWMutex
	executeFunc func(job *Job) error
}

// NewScheduler creates a new scheduler
func NewScheduler() *Scheduler {
	return &Scheduler{
		cron: cron.New(cron.WithSeconds()),
		jobs: make(map[string]*Job),
	}
}

// AddJob adds a new job to the scheduler
func (s *Scheduler) AddJob(job *Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.jobs[job.Name]; exists {
		return fmt.Errorf("job %s already exists", job.Name)
	}

	_, err := s.cron.AddFunc(job.Schedule, func() {
		s.runJob(job)
	})

	if err != nil {
		return fmt.Errorf("failed to add job %s: %v", job.Name, err)
	}

	s.jobs[job.Name] = job
	return nil
}

// RemoveJob removes a job from the scheduler
func (s *Scheduler) RemoveJob(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, exists := s.jobs[name]
	if !exists {
		return fmt.Errorf("job %s not found", name)
	}

	delete(s.jobs, name)
	// Note: In production, we'd need to get the cron entry ID to remove it
	return nil
}

// Start starts the scheduler
func (s *Scheduler) Start() {
	s.cron.Start()
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	s.cron.Stop()
}

// runJob executes a job
func (s *Scheduler) runJob(job *Job) {
	job.LastRun = time.Now()
	job.RunCount++

	if s.executeFunc != nil {
		if err := s.executeFunc(job); err != nil {
			fmt.Printf("Job %s failed: %v\n", job.Name, err)
		}
	}

	fmt.Printf("Job %s executed at %s\n", job.Name, job.LastRun.Format(time.RFC3339))
}

// SetExecuteFunc sets the function to call when jobs run
func (s *Scheduler) SetExecuteFunc(f func(job *Job) error) {
	s.executeFunc = f
}

// ListJobs returns all jobs
func (s *Scheduler) ListJobs() []*Job {
	s.mu.RLock()
	defer s.mu.RUnlock()

	jobs := make([]*Job, 0, len(s.jobs))
	for _, job := range s.jobs {
		jobs = append(jobs, job)
	}
	return jobs
}

// GetJob returns a specific job
func (s *Scheduler) GetJob(name string) (*Job, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	job, exists := s.jobs[name]
	if !exists {
		return nil, fmt.Errorf("job %s not found", name)
	}
	return job, nil
}

// Common cron schedules
var (
	EveryMinute   = "@every 1m"
	Every5Minutes = "@every 5m"
	Every15Minutes = "@every 15m"
	Every30Minutes = "@every 30m"
	EveryHour     = "@every 1h"
	EveryDay9AM   = "0 9 * * *"    // 9 AM daily
	EveryDay6AM   = "0 6 * * *"    // 6 AM daily
	EveryDay4PM   = "0 16 * * *"   // 4 PM daily
	EveryDay9PM   = "0 21 * * *"   // 9 PM daily
	Weekdays9AM   = "0 9 * * 1-5"  // 9 AM weekdays
)
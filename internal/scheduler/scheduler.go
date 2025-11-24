package scheduler

import (
	"fmt"
	"sync"
	"time"

	"satlogagent/internal/logger"
	"satlogagent/internal/transfer"
)

type ScheduleType string

const (
	ScheduleOnce     ScheduleType = "once"
	ScheduleDaily    ScheduleType = "daily"
	ScheduleWeekly   ScheduleType = "weekly"
	ScheduleInterval ScheduleType = "interval"
)

type ScheduledTask struct {
	ID              string
	Name            string
	Type            ScheduleType
	ScheduleTime    time.Time
	Interval        time.Duration
	LocalPath       string
	RemotePath      string
	Servers         []string
	Priority        transfer.Priority
	Enabled         bool
	LastRun         time.Time
	NextRun         time.Time
}

type Scheduler struct {
	tasks           map[string]*ScheduledTask
	transferManager transfer.ITransferManager
	mu              sync.RWMutex
	stopChan        chan struct{}
	running         bool
}

func NewScheduler(tm transfer.ITransferManager) *Scheduler {
	return &Scheduler{
		tasks:           make(map[string]*ScheduledTask),
		transferManager: tm,
		stopChan:        make(chan struct{}),
	}
}

func (s *Scheduler) AddTask(task *ScheduledTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task.ID == "" {
		task.ID = generateTaskID()
	}

	task.NextRun = s.calculateNextRun(task)

	s.tasks[task.ID] = task

	logger.Info("Scheduled task added: %s (next run: %s)", task.Name, task.NextRun.Format("2006-01-02 15:04:05"))

	return nil
}

func (s *Scheduler) RemoveTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[taskID]; !exists {
		return fmt.Errorf("task not found: %s", taskID)
	}

	delete(s.tasks, taskID)

	logger.Info("Scheduled task removed: %s", taskID)

	return nil
}

func (s *Scheduler) GetTask(taskID string) (*ScheduledTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	return task, nil
}

func (s *Scheduler) GetAllTasks() []*ScheduledTask {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*ScheduledTask, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return tasks
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	logger.Info("Scheduler started")

	go s.run()
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	s.mu.Unlock()

	close(s.stopChan)

	logger.Info("Scheduler stopped")
}

func (s *Scheduler) run() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.checkAndRunTasks()

		case <-s.stopChan:
			return
		}
	}
}

func (s *Scheduler) checkAndRunTasks() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()

	for _, task := range s.tasks {
		if !task.Enabled {
			continue
		}

		if now.After(task.NextRun) || now.Equal(task.NextRun) {
			go s.executeTask(task)

			task.LastRun = now
			task.NextRun = s.calculateNextRun(task)

			logger.Info("Task executed: %s (next run: %s)", task.Name, task.NextRun.Format("2006-01-02 15:04:05"))

			if task.Type == ScheduleOnce {
				task.Enabled = false
			}
		}
	}
}

func (s *Scheduler) executeTask(task *ScheduledTask) {
	logger.Info("Executing scheduled task: %s", task.Name)

	if s.transferManager != nil {
		s.transferManager.QueueTransfer(task.LocalPath, task.RemotePath, task.Servers)
	}
}

func (s *Scheduler) calculateNextRun(task *ScheduledTask) time.Time {
	now := time.Now()

	switch task.Type {
	case ScheduleOnce:
		return task.ScheduleTime

	case ScheduleDaily:
		next := time.Date(now.Year(), now.Month(), now.Day(),
			task.ScheduleTime.Hour(), task.ScheduleTime.Minute(), 0, 0, now.Location())

		if next.Before(now) {
			next = next.Add(24 * time.Hour)
		}

		return next

	case ScheduleWeekly:
		next := time.Date(now.Year(), now.Month(), now.Day(),
			task.ScheduleTime.Hour(), task.ScheduleTime.Minute(), 0, 0, now.Location())

		for next.Weekday() != task.ScheduleTime.Weekday() || next.Before(now) {
			next = next.Add(24 * time.Hour)
		}

		return next

	case ScheduleInterval:
		if task.LastRun.IsZero() {
			return now.Add(task.Interval)
		}
		return task.LastRun.Add(task.Interval)

	default:
		return now
	}
}

func generateTaskID() string {
	return fmt.Sprintf("TASK-%d", time.Now().UnixNano())
}

func (s *Scheduler) EnableTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found: %s", taskID)
	}

	task.Enabled = true
	task.NextRun = s.calculateNextRun(task)

	logger.Info("Task enabled: %s", task.Name)

	return nil
}

func (s *Scheduler) DisableTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found: %s", taskID)
	}

	task.Enabled = false

	logger.Info("Task disabled: %s", task.Name)

	return nil
}

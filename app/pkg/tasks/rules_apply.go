package tasks

import (
	"context"
	"time"

	"github.com/mikestefanello/backlite"
)

// RulesApply is a durable request to apply one user's rules to existing links.
type RulesApply struct {
	UserID int `json:"user_id"`
}

// Config names the queue and bounds its retries and execution time.
func (RulesApply) Config() backlite.QueueConfig {
	return backlite.QueueConfig{Retention: MonitorHistory(), Name: "rules.apply", MaxAttempts: 3, Timeout: 5 * time.Minute, Backoff: 30 * time.Second}
}

// RulesRunner is the work a rules-apply job asks the rules service to do.
type RulesRunner interface {
	ApplyAll(context.Context, int) error
}

// RegisterRulesApply registers the queue before the task dispatcher starts.
func RegisterRulesApply(service *Service, runner RulesRunner) {
	service.Client.Register(backlite.NewQueue(func(ctx context.Context, task RulesApply) error { return runner.ApplyAll(ctx, task.UserID) }))
}

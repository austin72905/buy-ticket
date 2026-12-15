package service

import (
	"context"

	"buy-ticket/log"
	"buy-ticket/svc-bg-schedule/repository"
)

// JobGuard 防止單一排程程序同時執行相同工作。
type JobGuard struct {
	runs *repository.LocalJobRuns
}

// NewJobGuard 建立排程使用的本機工作防重入機制。
func NewJobGuard() *JobGuard {
	return &JobGuard{runs: repository.NewLocalJobRuns()}
}

// Run 在工作未執行時執行它，並在結束後釋放工作名稱。
func (g *JobGuard) Run(ctx context.Context, jobName string, run func(context.Context)) {
	if !g.runs.TryStart(jobName) {
		log.Info(ctx, "scheduler job skipped", "job_name", jobName, "reason", "already_running")
		return
	}
	defer g.runs.Finish(jobName)
	run(ctx)
}

package repository

import "sync"

// LocalJobRuns 記錄同一個排程程序內正在執行的工作。
type LocalJobRuns struct {
	mu      sync.Mutex
	running map[string]struct{}
}

// NewLocalJobRuns 建立本機排程工作紀錄。
func NewLocalJobRuns() *LocalJobRuns {
	return &LocalJobRuns{running: make(map[string]struct{})}
}

// TryStart 保留一個工作名稱，已經在執行時回傳 false。
func (r *LocalJobRuns) TryStart(jobName string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.running[jobName]; exists {
		return false
	}
	r.running[jobName] = struct{}{}
	return true
}

// Finish 清除指定工作正在執行的紀錄。
func (r *LocalJobRuns) Finish(jobName string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.running, jobName)
}

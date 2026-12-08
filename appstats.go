package main

import (
	goruntime "runtime"
	"sync"
	"time"
)

// AppStats is what the status bar shows about SwitchDesk itself.
type AppStats struct {
	Version string  `json:"version"`
	MemMB   float64 `json:"memMB"` // memory the app's Go side holds
	CPU     float64 `json:"cpu"`   // percent of one core since the last call
}

var (
	statMu   sync.Mutex
	statCPU  time.Duration
	statWall time.Time
)

// AppStats reports the app's memory and processor use.
func (a *App) AppStats() AppStats {
	var ms goruntime.MemStats
	goruntime.ReadMemStats(&ms)
	st := AppStats{Version: Version, MemMB: float64(ms.Sys-ms.HeapReleased) / (1 << 20)}
	statMu.Lock()
	defer statMu.Unlock()
	now, cpu := time.Now(), cpuTime()
	if !statWall.IsZero() {
		if wall := now.Sub(statWall); wall > 0 {
			st.CPU = 100 * float64(cpu-statCPU) / float64(wall)
		}
	}
	statCPU, statWall = cpu, now
	return st
}

package main

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	cos "github.com/tencentyun/cos-go-sdk-v5"
)

type progress struct {
	out      io.Writer
	mu       sync.Mutex
	last     time.Time
	total    int64
	finished bool
}

func (p *progress) ProgressChangedCallback(e *cos.ProgressEvent) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.finished || (e.EventType != cos.ProgressStartedEvent && e.EventType != cos.ProgressDataEvent) {
		return
	}
	p.total = e.TotalBytes
	if e.EventType == cos.ProgressDataEvent && time.Since(p.last) < 150*time.Millisecond {
		return
	}
	percent := 0
	if p.total > 0 {
		percent = min(99, int(100*float64(e.ConsumedBytes)/float64(p.total)))
	}
	p.draw(percent, e.ConsumedBytes)
	p.last = time.Now()
}

func (p *progress) draw(percent int, n int64) {
	filled := percent / 5
	fmt.Fprintf(p.out, "\r上传 [%s%s] %3d%%  %s / %s    ", strings.Repeat("=", filled), strings.Repeat("-", 20-filled), percent, size(n), size(p.total))
}

func (p *progress) finish(success bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.finished = true
	if success {
		p.draw(100, p.total)
	}
	if success || !p.last.IsZero() {
		fmt.Fprintln(p.out)
	}
}

func size(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	v := float64(n)
	for _, unit := range []string{"KiB", "MiB", "GiB", "TiB"} {
		v /= 1024
		if v < 1024 || unit == "TiB" {
			return fmt.Sprintf("%.1f %s", v, unit)
		}
	}
	return ""
}

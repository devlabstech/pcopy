package main

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/devlabs/pcopy/internal/copytree"
)

type progressReporter struct {
	output      io.Writer
	interactive bool
	started     time.Time
	lastDraw    time.Time
	lastPercent int
}

func newProgressReporter(output io.Writer, interactive bool) *progressReporter {
	return &progressReporter{output: output, interactive: interactive, started: time.Now(), lastPercent: -1}
}

func (r *progressReporter) update(progress copytree.Progress) {
	percent := 100
	if progress.TotalFiles > 0 {
		percent = progress.Files * 100 / progress.TotalFiles
	}
	now := time.Now()
	complete := progress.Files >= progress.TotalFiles
	if !complete && !r.lastDraw.IsZero() && now.Sub(r.lastDraw) < 80*time.Millisecond {
		return
	}
	if !r.interactive && !complete && percent < r.lastPercent+10 {
		return
	}
	r.lastDraw = now
	r.lastPercent = percent

	line := r.line(progress, percent, now.Sub(r.started))
	if r.interactive {
		fmt.Fprintf(r.output, "\r\x1b[2K%s", line)
		if complete {
			fmt.Fprintln(r.output)
		}
		return
	}
	fmt.Fprintln(r.output, line)
}

func (r *progressReporter) line(progress copytree.Progress, percent int, elapsed time.Duration) string {
	const width = 20
	filled := percent * width / 100
	if filled > width {
		filled = width
	}
	bar := strings.Repeat("=", filled) + strings.Repeat("-", width-filled)
	rate := "--/s"
	if elapsed > 0 && progress.Bytes > 0 {
		rate = formatBytes(int64(float64(progress.Bytes)/elapsed.Seconds())) + "/s"
	}
	current := filepath.ToSlash(progress.Current)
	if len(current) > 32 {
		current = "..." + current[len(current)-29:]
	}
	data := formatBytes(progress.Bytes) + "/" + formatBytes(progress.TotalBytes)
	return fmt.Sprintf("[%s] %3d%%  %d/%d files  %s  %s  %s",
		bar, percent, progress.Files, progress.TotalFiles, data, rate, current)
}

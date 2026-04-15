package main

import (
	"fmt"
	"math"
	"time"

	"github.com/fatih/color"
)

type RateLimitInfo struct {
	Label     string
	UsedPct   float64
	ResetsAt  time.Time
	WindowLen time.Duration
}

func newRateLimitInfo(label string, window time.Duration, w *RateWindow, now time.Time) *RateLimitInfo {
	if w == nil {
		return nil
	}
	resetsAt := time.Unix(w.ResetsAt, 0)
	if !resetsAt.After(now) {
		return nil
	}
	return &RateLimitInfo{
		Label:     label,
		UsedPct:   w.UsedPercentage,
		ResetsAt:  resetsAt,
		WindowLen: window,
	}
}

func (r *RateLimitInfo) ToPercentSection() Section {
	return Section{
		Content: fmt.Sprintf("%s %.0f%%", r.Label, r.UsedPct),
		Color:   quotaColor(r.UsedPct),
	}
}

func (r *RateLimitInfo) ToPaceSection(now time.Time) Section {
	delta, ok := r.paceDelta(now)
	if !ok {
		return Section{}
	}
	abs := math.Abs(delta)
	switch {
	case delta > 1:
		return Section{
			Content: fmt.Sprintf("⇡%.0f%%", abs),
			Color:   color.New(color.FgRed),
		}
	case delta < -1:
		return Section{
			Content: fmt.Sprintf("⇣%.0f%%", abs),
			Color:   color.New(color.FgGreen),
		}
	default:
		return Section{Content: "⇢0%"}
	}
}

func (r *RateLimitInfo) ToResetSection(now time.Time) Section {
	remaining := r.ResetsAt.Sub(now)
	if remaining <= 0 {
		return Section{}
	}
	return Section{
		Content: fmt.Sprintf("%s→%s", r.Label, humanDuration(remaining)),
	}
}

func (r *RateLimitInfo) paceDelta(now time.Time) (float64, bool) {
	remaining := r.ResetsAt.Sub(now)
	if remaining <= 0 || remaining > r.WindowLen {
		return 0, false
	}
	elapsed := r.WindowLen - remaining
	expected := float64(elapsed) / float64(r.WindowLen) * 100
	return r.UsedPct - expected, true
}

func quotaColor(pct float64) *color.Color {
	switch {
	case pct >= ThresholdCrit:
		return color.New(color.FgRed)
	case pct >= ThresholdWarn:
		return color.New(color.FgYellow)
	default:
		return color.New(color.FgGreen)
	}
}

func humanDuration(d time.Duration) string {
	d = d.Truncate(time.Minute)
	if d >= 24*time.Hour {
		days := int(d / (24 * time.Hour))
		h := int((d % (24 * time.Hour)) / time.Hour)
		if h == 0 {
			return fmt.Sprintf("%dd", days)
		}
		return fmt.Sprintf("%dd%dh", days, h)
	}
	h := int(d / time.Hour)
	m := int((d % time.Hour) / time.Minute)
	if h > 0 {
		if m == 0 {
			return fmt.Sprintf("%dh", h)
		}
		return fmt.Sprintf("%dh%dm", h, m)
	}
	if m == 0 {
		return "<1m"
	}
	return fmt.Sprintf("%dm", m)
}

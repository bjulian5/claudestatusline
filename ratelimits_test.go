package main

import (
	"strings"
	"testing"
	"time"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
)

func TestNewRateLimitInfo(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)

	t.Run("nil window returns nil", func(t *testing.T) {
		assert.Nil(t, newRateLimitInfo("5h", 5*time.Hour, nil, now))
	})

	t.Run("stale (resets in past) returns nil", func(t *testing.T) {
		w := &RateWindow{UsedPercentage: 50, ResetsAt: now.Add(-time.Minute).Unix()}
		assert.Nil(t, newRateLimitInfo("5h", 5*time.Hour, w, now))
	})

	t.Run("zero ResetsAt (missing field) returns nil", func(t *testing.T) {
		w := &RateWindow{UsedPercentage: 50, ResetsAt: 0}
		assert.Nil(t, newRateLimitInfo("7d", 7*24*time.Hour, w, now))
	})

	t.Run("fresh returns populated info", func(t *testing.T) {
		w := &RateWindow{UsedPercentage: 42, ResetsAt: now.Add(time.Hour).Unix()}
		r := newRateLimitInfo("5h", 5*time.Hour, w, now)
		assert.NotNil(t, r)
		assert.Equal(t, "5h", r.Label)
		assert.Equal(t, 42.0, r.UsedPct)
		assert.Equal(t, 5*time.Hour, r.WindowLen)
	})
}

func TestRateLimitInfoPaceDelta(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)

	tests := []struct {
		name     string
		usedPct  float64
		window   time.Duration
		resetsIn time.Duration
		wantOK   bool
		wantSign int // -1, 0, +1
	}{
		{
			name:     "on pace",
			usedPct:  50,
			window:   5 * time.Hour,
			resetsIn: 2*time.Hour + 30*time.Minute, // 50% elapsed
			wantOK:   true,
			wantSign: 0,
		},
		{
			name:     "ahead (burning faster)",
			usedPct:  80,
			window:   5 * time.Hour,
			resetsIn: 4 * time.Hour, // 20% elapsed, used 80% → +60
			wantOK:   true,
			wantSign: 1,
		},
		{
			name:     "behind (headroom)",
			usedPct:  10,
			window:   5 * time.Hour,
			resetsIn: 1 * time.Hour, // 80% elapsed, used 10% → -70
			wantOK:   true,
			wantSign: -1,
		},
		{
			name:     "stale (reset already passed)",
			usedPct:  50,
			window:   5 * time.Hour,
			resetsIn: -time.Minute,
			wantOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &RateLimitInfo{
				Label:     "5h",
				UsedPct:   tt.usedPct,
				ResetsAt:  now.Add(tt.resetsIn),
				WindowLen: tt.window,
			}
			delta, ok := r.paceDelta(now)
			assert.Equal(t, tt.wantOK, ok)
			if !tt.wantOK {
				return
			}
			switch tt.wantSign {
			case 1:
				assert.Greater(t, delta, 0.0)
			case -1:
				assert.Less(t, delta, 0.0)
			case 0:
				assert.InDelta(t, 0.0, delta, 1.0)
			}
		})
	}
}

func TestToPercentSectionColor(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name      string
		pct       float64
		wantColor *color.Color
	}{
		{"green low", 30, color.New(color.FgGreen)},
		{"yellow mid", 65, color.New(color.FgYellow)},
		{"red high", 85, color.New(color.FgRed)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &RateLimitInfo{Label: "7d", UsedPct: tt.pct, WindowLen: 7 * 24 * time.Hour, ResetsAt: now.Add(time.Hour)}
			s := r.ToPercentSection()
			assert.Contains(t, s.Content, "7d")
			assert.Equal(t, tt.wantColor, s.Color)
		})
	}
}

func TestToPaceSectionArrows(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)

	ahead := &RateLimitInfo{UsedPct: 80, WindowLen: 5 * time.Hour, ResetsAt: now.Add(4 * time.Hour)}
	behind := &RateLimitInfo{UsedPct: 5, WindowLen: 5 * time.Hour, ResetsAt: now.Add(time.Hour)}
	onTrack := &RateLimitInfo{UsedPct: 50, WindowLen: 5 * time.Hour, ResetsAt: now.Add(2*time.Hour + 30*time.Minute)}
	stale := &RateLimitInfo{UsedPct: 50, WindowLen: 5 * time.Hour, ResetsAt: now.Add(-time.Minute)}

	aheadS := ahead.ToPaceSection(now)
	assert.True(t, strings.HasPrefix(aheadS.Content, "⇡"), "ahead should start with ⇡, got %q", aheadS.Content)
	assert.Equal(t, color.New(color.FgRed), aheadS.Color)

	behindS := behind.ToPaceSection(now)
	assert.True(t, strings.HasPrefix(behindS.Content, "⇣"), "behind should start with ⇣, got %q", behindS.Content)
	assert.Equal(t, color.New(color.FgGreen), behindS.Color)

	onTrackS := onTrack.ToPaceSection(now)
	assert.Contains(t, onTrackS.Content, "⇢")

	staleS := stale.ToPaceSection(now)
	assert.Empty(t, staleS.Content)
}

func TestToResetSection(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	tests := []struct {
		name     string
		resetsIn time.Duration
		want     string
	}{
		{"hours and minutes", 4*time.Hour + 12*time.Minute, "5h→4h12m"},
		{"whole hours", 3 * time.Hour, "5h→3h"},
		{"minutes only", 45 * time.Minute, "5h→45m"},
		{"under a minute", 30 * time.Second, "5h→<1m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &RateLimitInfo{Label: "5h", WindowLen: 5 * time.Hour, ResetsAt: now.Add(tt.resetsIn)}
			s := r.ToResetSection(now)
			assert.Equal(t, tt.want, s.Content)
		})
	}
}

func TestToResetSectionStale(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	r := &RateLimitInfo{Label: "5h", WindowLen: 5 * time.Hour, ResetsAt: now.Add(-time.Second)}
	assert.Empty(t, r.ToResetSection(now).Content)
}

func TestHumanDuration(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{5 * 24 * time.Hour, "5d"},
		{4*24*time.Hour + 23*time.Hour, "4d23h"},
		{2*24*time.Hour + 7*time.Hour, "2d7h"},
		{24 * time.Hour, "1d"},
		{2*time.Hour + 30*time.Minute, "2h30m"},
		{5 * time.Hour, "5h"},
		{45 * time.Minute, "45m"},
		{30 * time.Second, "<1m"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, humanDuration(tt.d))
		})
	}
}

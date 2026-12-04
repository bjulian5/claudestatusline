package main

import (
	"strings"
	"testing"
	"time"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusLineString(t *testing.T) {
	tests := []struct {
		name     string
		line     StatusLine
		contains []string
	}{
		{
			name: "basic status line",
			line: StatusLine{
				Separator: " | ",
				Sections: []Section{
					{Icon: "👤", Content: "user@host"},
					{Icon: "📁", Content: "project"},
				},
			},
			contains: []string{"👤 user@host", "📁 project", " | "},
		},
		{
			name: "custom separator",
			line: StatusLine{
				Separator: " :: ",
				Sections: []Section{
					{Icon: "🤖", Content: "claude"},
					{Icon: "💰", Content: "$0.05"},
				},
			},
			contains: []string{"🤖 claude", "💰 $0.05", " :: "},
		},
		{
			name: "section without icon",
			line: StatusLine{
				Separator: " | ",
				Sections: []Section{
					{Content: "no-icon-section"},
					{Icon: "✓", Content: "with-icon"},
				},
			},
			contains: []string{"no-icon-section", "✓ with-icon"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			color.NoColor = true
			defer func() { color.NoColor = false }()

			result := tt.line.String()

			for _, expected := range tt.contains {
				assert.Contains(t, result, expected, "StatusLine output should contain %q", expected)
			}
		})
	}
}

func TestSectionString(t *testing.T) {
	tests := []struct {
		name     string
		section  Section
		expected string
	}{
		{
			name:     "section with icon",
			section:  Section{Icon: "📁", Content: "folder"},
			expected: "📁 folder",
		},
		{
			name:     "section without icon",
			section:  Section{Content: "plain"},
			expected: "plain",
		},
		{
			name:     "empty section",
			section:  Section{},
			expected: "",
		},
		{
			name:     "icon without content",
			section:  Section{Icon: "🤖"},
			expected: "🤖 ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			color.NoColor = true
			defer func() { color.NoColor = false }()

			result := tt.section.String()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSectionWithColor(t *testing.T) {
	color.NoColor = false
	defer func() { color.NoColor = true }()

	section := Section{
		Icon:    "🤖",
		Content: "colored",
		Color:   color.New(color.FgGreen),
	}

	result := section.String()
	assert.Contains(t, result, "🤖 colored", "Colored section should contain icon and content")
	assert.Contains(t, result, "\x1b[", "Colored section should contain ANSI escape codes")
}

func TestNewStatusLineFromEvent(t *testing.T) {
	t.Run("successful creation", func(t *testing.T) {
		event := &StatusHookEvent{
			TranscriptPath: "/tmp/nonexistent.jsonl",
			Model: Model{
				DisplayName: "Claude 3",
			},
			Workspace: Workspace{
				CurrentDir: "/home/user/project",
			},
			Cost: Cost{
				TotalCostUSD: 0.0542,
			},
		}

		opts := DefaultOptions()
		opts.Show7d = false
		opts.ShowPace = false
		opts.Show5hReset = false
		opts.Show7dReset = false
		statusLine, err := NewStatusLineFromEvent(event, opts)
		require.NoError(t, err)
		require.NotNil(t, statusLine)

		assert.Equal(t, " | ", statusLine.Separator)
		assert.Len(t, statusLine.Sections, 5, "Should have 5 sections: user, dir, model, cost, context")

		assert.Contains(t, statusLine.Sections[0].Content, "@")
		assert.Equal(t, "project", statusLine.Sections[1].Content)
		assert.Equal(t, "Claude 3", statusLine.Sections[2].Content)
		assert.Equal(t, "0.0542", statusLine.Sections[3].Content)
	})
}

func TestStatusLineWithRateLimits(t *testing.T) {
	withTempCacheDir(t)
	color.NoColor = true
	defer func() { color.NoColor = false }()

	resetFiveHour := time.Now().Add(4 * time.Hour).Unix()
	resetSevenDay := time.Now().Add(5 * 24 * time.Hour).Unix()

	event := &StatusHookEvent{
		Model:     Model{DisplayName: "Claude 3"},
		Workspace: Workspace{CurrentDir: "/home/user/project"},
		RateLimits: &RateLimits{
			FiveHour: &RateWindow{UsedPercentage: 22, ResetsAt: resetFiveHour},
			SevenDay: &RateWindow{UsedPercentage: 8, ResetsAt: resetSevenDay},
		},
	}

	t.Run("defaults show 7d, pace, and resets", func(t *testing.T) {
		sl, err := NewStatusLineFromEvent(event, DefaultOptions())
		require.NoError(t, err)
		out := sl.String()
		assert.Contains(t, out, "7d 8%")
		assert.Contains(t, out, "7d→")
		hasArrow := false
		for _, r := range []string{"⇡", "⇣", "⇢"} {
			if strings.Contains(out, r) {
				hasArrow = true
				break
			}
		}
		assert.True(t, hasArrow, "output %q should contain a pace arrow", out)
	})

	t.Run("all flags on", func(t *testing.T) {
		opts := StatusLineOptions{Show5h: true, Show7d: true, ShowPace: true, Show5hReset: true, Show7dReset: true, PaceWindow: "5h"}
		sl, err := NewStatusLineFromEvent(event, opts)
		require.NoError(t, err)
		out := sl.String()
		assert.Contains(t, out, "5h 22%")
		assert.Contains(t, out, "7d 8%")
		assert.Contains(t, out, "5h→")
		assert.Contains(t, out, "7d→")
	})

	t.Run("all flags off", func(t *testing.T) {
		opts := StatusLineOptions{}
		sl, err := NewStatusLineFromEvent(event, opts)
		require.NoError(t, err)
		out := sl.String()
		assert.NotContains(t, out, "7d ")
		assert.NotContains(t, out, "5h ")
		assert.NotContains(t, out, "⇡")
		assert.NotContains(t, out, "⇣")
	})
}

func TestShortHostname(t *testing.T) {
	tests := []struct {
		name     string
		hostname string
		expected string
	}{
		{"mDNS local name", "Julians-MacBook-Pro.local", "Julians-MacBook-Pro"},
		{"fqdn", "host.example.com", "host"},
		{"already short", "Julians-MacBook-Pro", "Julians-MacBook-Pro"},
		{"empty", "", ""},
		{"leading dot kept", ".local", ".local"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, shortHostname(tt.hostname))
		})
	}
}

func TestStatusLineDefaultSeparator(t *testing.T) {
	sl := StatusLine{
		Sections: []Section{
			{Content: "first"},
			{Content: "second"},
		},
	}

	result := sl.String()
	assert.Contains(t, result, " | ", "Should use default separator when not specified")
}

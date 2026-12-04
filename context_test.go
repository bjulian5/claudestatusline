package main

import (
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
)

func TestContextInfoToSection(t *testing.T) {
	tests := []struct {
		name           string
		context        ContextInfo
		expectedBlocks int
		expectedColor  *color.Color
		containsText   []string
	}{
		{
			name: "low usage green",
			context: ContextInfo{
				UsedTokens:    15000,
				MaxTokenCount: 200000,
				UsedPct:       7.5,
			},
			expectedBlocks: 0,
			expectedColor:  color.New(color.FgGreen),
			containsText:   []string{"15k/200k", "(8%)"},
		},
		{
			name: "medium usage yellow",
			context: ContextInfo{
				UsedTokens:    140000,
				MaxTokenCount: 200000,
				UsedPct:       70,
			},
			expectedBlocks: 7,
			expectedColor:  color.New(color.FgYellow),
			containsText:   []string{"140k/200k", "(70%)"},
		},
		{
			name: "high usage red",
			context: ContextInfo{
				UsedTokens:    180000,
				MaxTokenCount: 200000,
				UsedPct:       90,
			},
			expectedBlocks: 9,
			expectedColor:  color.New(color.FgRed),
			containsText:   []string{"180k/200k", "(90%)"},
		},
		{
			name: "zero tokens",
			context: ContextInfo{
				UsedTokens:    0,
				MaxTokenCount: 200000,
				UsedPct:       0,
			},
			expectedBlocks: 0,
			expectedColor:  color.New(color.FgGreen),
			containsText:   []string{"0/200k", "(0%)"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			section := tt.context.ToSection()

			assert.Empty(t, section.Icon, "Context section should have no icon")

			for _, text := range tt.containsText {
				assert.Contains(t, section.Content, text)
			}

			if tt.expectedColor != nil {
				assert.Equal(t, tt.expectedColor, section.Color)
			}
		})
	}
}

func TestContextInfoGetContextColor(t *testing.T) {
	tests := []struct {
		name     string
		context  ContextInfo
		expected *color.Color
	}{
		{
			name: "green under 60%",
			context: ContextInfo{
				UsedPct: 30,
			},
			expected: color.New(color.FgGreen),
		},
		{
			name: "yellow at 65%",
			context: ContextInfo{
				UsedPct: 65,
			},
			expected: color.New(color.FgYellow),
		},
		{
			name: "red at 85%",
			context: ContextInfo{
				UsedPct: 85,
			},
			expected: color.New(color.FgRed),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.context.getContextColor()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatTokenCount(t *testing.T) {
	tests := []struct {
		tokens   int
		expected string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1k"},
		{1500, "2k"},
		{150000, "150k"},
		{200000, "200k"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := formatTokenCount(tt.tokens)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestContextVisualization(t *testing.T) {
	context := ContextInfo{
		UsedTokens:    100000,
		MaxTokenCount: 200000,
		UsedPct:       50,
	}

	section := context.ToSection()

	assert.Contains(t, section.Content, "⛁⛁⛁⛁⛁", "Should have 5 filled blocks for 50%")
	assert.Contains(t, section.Content, "⛶⛶⛶⛶⛶", "Should have 5 empty blocks for 50%")
}

func TestNewContextInfo(t *testing.T) {
	usage := CurrentUsage{
		InputTokens:              4,
		OutputTokens:             871,
		CacheCreationInputTokens: 995,
		CacheReadInputTokens:     182158,
	}

	tests := []struct {
		name              string
		window            ContextWindow
		autoCompactWindow int
		expected          ContextInfo
	}{
		{
			name:              "auto-compact window is the limit",
			window:            ContextWindow{ContextWindowSize: 1000000, CurrentUsage: usage, UsedPercentage: 55},
			autoCompactWindow: 333000,
			expected:          ContextInfo{UsedTokens: 183157, MaxTokenCount: 333000, UsedPct: 183157.0 / 333000 * 100},
		},
		{
			name:     "full window without an auto-compact window",
			window:   ContextWindow{ContextWindowSize: 1000000, CurrentUsage: usage, UsedPercentage: 55},
			expected: ContextInfo{UsedTokens: 183157, MaxTokenCount: 1000000, UsedPct: 183157.0 / 1000000 * 100},
		},
		{
			name:              "auto-compact window above the model window is ignored",
			window:            ContextWindow{ContextWindowSize: 200000, CurrentUsage: usage},
			autoCompactWindow: 333000,
			expected:          ContextInfo{UsedTokens: 183157, MaxTokenCount: 200000, UsedPct: 183157.0 / 200000 * 100},
		},
		{
			name:     "empty event",
			window:   ContextWindow{},
			expected: ContextInfo{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewContextInfo(tt.window, tt.autoCompactWindow)
			assert.Equal(t, tt.expected.UsedTokens, got.UsedTokens)
			assert.Equal(t, tt.expected.MaxTokenCount, got.MaxTokenCount)
			assert.InDelta(t, tt.expected.UsedPct, got.UsedPct, 0.0001)
		})
	}
}

func TestParseTokenCount(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"333000", 333000},
		{"333k", 333000},
		{"400K", 400000},
		{"1M", 1000000},
		{"1.5m", 1500000},
		{" 200k ", 200000},
		{"", 0},
		{"lots", 0},
		{"-5", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, parseTokenCount(tt.input))
		})
	}
}

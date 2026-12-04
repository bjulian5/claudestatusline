package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/fatih/color"
)

const (
	BlocksFull    = 10
	ThresholdWarn = 60
	ThresholdCrit = 80
)

type ContextInfo struct {
	UsedTokens    int
	MaxTokenCount int
	UsedPct       float64
}

const autoCompactWindowEnv = "CLAUDE_CODE_AUTO_COMPACT_WINDOW"

// NewContextInfo measures usage against the auto-compact window when one is
// set, since that is where the session compacts. It ignores the event's
// used_percentage, whose denominator differs across Claude Code versions.
func NewContextInfo(cw ContextWindow, autoCompactWindow int) *ContextInfo {
	used := cw.CurrentUsage.InputTokens + cw.CurrentUsage.CacheCreationInputTokens + cw.CurrentUsage.CacheReadInputTokens

	limit := cw.ContextWindowSize
	if autoCompactWindow > 0 && (limit == 0 || autoCompactWindow < limit) {
		limit = autoCompactWindow
	}

	var pct float64
	if limit > 0 {
		pct = float64(used) / float64(limit) * 100
	}

	return &ContextInfo{UsedTokens: used, MaxTokenCount: limit, UsedPct: pct}
}

// parseTokenCount reads a count such as "333000", "333k" or "1M", returning 0
// when the value is empty or malformed.
func parseTokenCount(s string) int {
	s = strings.ToLower(strings.TrimSpace(s))
	multiplier := 1
	switch {
	case strings.HasSuffix(s, "k"):
		multiplier, s = 1_000, strings.TrimSuffix(s, "k")
	case strings.HasSuffix(s, "m"):
		multiplier, s = 1_000_000, strings.TrimSuffix(s, "m")
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || n < 0 {
		return 0
	}
	return int(n * float64(multiplier))
}

func (c *ContextInfo) ToSection() Section {
	// Create blocks visualization
	filledBlocks := int(c.UsedPct / BlocksFull)
	partialBlock := int(c.UsedPct)%BlocksFull >= 5

	var blocks []rune
	for i := range BlocksFull {
		if i < filledBlocks {
			blocks = append(blocks, '⛁')
		} else if i == filledBlocks && partialBlock {
			blocks = append(blocks, '⛀')
		} else {
			blocks = append(blocks, '⛶')
		}
	}

	// Format token counts with k notation
	usedK := formatTokenCount(c.UsedTokens)
	maxK := formatTokenCount(c.MaxTokenCount)

	content := fmt.Sprintf("%s %s/%s (%.0f%%)",
		string(blocks), usedK, maxK, c.UsedPct)

	return Section{
		Content: content,
		Color:   c.getContextColor(),
	}
}

func (c *ContextInfo) getContextColor() *color.Color {
	if c.UsedPct < ThresholdWarn {
		return color.New(color.FgGreen)
	} else if c.UsedPct < ThresholdCrit {
		return color.New(color.FgYellow)
	} else {
		return color.New(color.FgRed)
	}
}

func formatTokenCount(tokens int) string {
	if tokens >= 1000 {
		return fmt.Sprintf("%.0fk", float64(tokens)/1000)
	}
	return fmt.Sprintf("%d", tokens)
}

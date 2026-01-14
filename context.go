package main

import (
	"fmt"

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

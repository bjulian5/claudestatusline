package main

import (
	"cmp"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"github.com/fatih/color"
)

type StatusLine struct {
	Separator string
	Sections  []Section
}

type Section struct {
	Icon    string
	Content string
	Color   *color.Color
}

type StatusLineOptions struct {
	Show5h      bool
	Show7d      bool
	ShowPace    bool
	Show5hReset bool
	Show7dReset bool
	PaceWindow  string // "5h" or "7d"
}

func DefaultOptions() StatusLineOptions {
	return StatusLineOptions{
		Show5h:      false,
		Show7d:      true,
		ShowPace:    true,
		Show5hReset: false,
		Show7dReset: true,
		PaceWindow:  "7d",
	}
}

func (s *StatusLine) String() string {
	separator := cmp.Or(s.Separator, " | ")
	parts := make([]string, len(s.Sections))
	for i, section := range s.Sections {
		parts[i] = section.String()
	}
	return strings.Join(parts, separator)
}

func (s Section) String() string {
	content := s.Content
	if s.Icon != "" {
		content = fmt.Sprintf("%s %s", s.Icon, s.Content)
	}

	if s.Color != nil {
		return s.Color.Sprint(content)
	}
	return content
}

// shortHostname strips the domain suffix from a hostname, e.g.
// "Julians-MacBook-Pro.local" -> "Julians-MacBook-Pro". On some networks
// os.Hostname() returns an FQDN or mDNS (.local) name; we only want the leaf.
func shortHostname(hostname string) string {
	if i := strings.IndexByte(hostname, '.'); i > 0 {
		return hostname[:i]
	}
	return hostname
}

func NewStatusLineFromEvent(event *StatusHookEvent, opts StatusLineOptions) (*StatusLine, error) {
	user := cmp.Or(os.Getenv("USER"), "unknown")
	hostname, err := os.Hostname()
	if err != nil {
		return nil, fmt.Errorf("failed to get hostname: %w", err)
	}

	usedPct := event.ContextWindow.UsedPercentage
	maxTokens := event.ContextWindow.ContextWindowSize
	usedTokens := int(usedPct / 100.0 * float64(maxTokens))

	context := &ContextInfo{
		UsedTokens:    usedTokens,
		MaxTokenCount: maxTokens,
		UsedPct:       usedPct,
	}

	sections := []Section{
		{
			Icon:    "",
			Content: fmt.Sprintf("%s@%s", user, shortHostname(hostname)),
		},
		{
			Icon:    "",
			Content: path.Base(event.Workspace.CurrentDir),
			Color:   color.New(color.FgCyan),
		},
	}

	if branch, err := GetGitBranch(event.Workspace.CurrentDir); err == nil {
		sections = append(sections, Section{
			Icon:    "",
			Content: branch,
			Color:   color.New(color.FgMagenta),
		})
	}

	sections = append(sections, Section{
		Icon:    "",
		Content: event.Model.DisplayName,
		Color:   color.New(color.FgGreen),
	})

	sections = append(sections, rateLimitSections(event, opts, time.Now())...)

	sections = append(sections, []Section{
		{
			Icon:    "",
			Content: fmt.Sprintf("%.4f", event.Cost.TotalCostUSD),
			Color:   color.New(color.FgYellow),
		},
		context.ToSection(),
	}...)

	return &StatusLine{
		Separator: " | ",
		Sections:  sections,
	}, nil
}

func rateLimitSections(event *StatusHookEvent, opts StatusLineOptions, now time.Time) []Section {
	rl := event.RateLimits
	if rl != nil {
		_ = SaveCachedRateLimits(rl)
	} else {
		if cached, err := LoadCachedRateLimits(); err == nil {
			rl = cached
		}
	}
	if rl == nil {
		return nil
	}

	fiveHour := newRateLimitInfo("5h", 5*time.Hour, rl.FiveHour, now)
	sevenDay := newRateLimitInfo("7d", 7*24*time.Hour, rl.SevenDay, now)

	var out []Section
	add := func(s Section) {
		if s.Content != "" {
			out = append(out, s)
		}
	}

	if opts.Show5h && fiveHour != nil {
		add(fiveHour.ToPercentSection())
	}
	if opts.Show7d && sevenDay != nil {
		add(sevenDay.ToPercentSection())
	}
	if opts.ShowPace {
		pace := sevenDay
		if opts.PaceWindow == "5h" {
			pace = fiveHour
		}
		if pace != nil {
			add(pace.ToPaceSection(now))
		}
	}
	if opts.Show5hReset && fiveHour != nil {
		add(fiveHour.ToResetSection(now))
	}
	if opts.Show7dReset && sevenDay != nil {
		add(sevenDay.ToResetSection(now))
	}
	return out
}

package ui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

const (
	barWidth = 25
	barChar  = "🬋" // ❙ 🬋 ▆ ❘ ❚ █ ━ ▭ ╼ ━ 🬋
	gapX     = 1
	gapY     = 0
)

type CardConfig struct {
	Title string
	Lines []string
	Width int
}

type CardSection struct {
	Left  []CardConfig
	Right []CardConfig
}

func processCardConfigs(configs []CardConfig) ([]string, int) {
	if len(configs) == 0 {
		return []string{}, 0
	}

	// Find max width across all configs
	maxWidth := 0
	for _, config := range configs {
		maxWidth = max(maxWidth, config.Width)
		maxWidth = max(maxWidth, visibleWidth(config.Title))

		for _, line := range config.Lines {
			maxWidth = max(maxWidth, visibleWidth(line))
		}
	}

	// Create cards using the max width
	var allCards []string
	var finalCardWidth int
	for _, config := range configs {
		cardLines, cardWidth := cardify(config.Lines, config.Title, maxWidth)
		finalCardWidth = cardWidth
		for range gapY {
			allCards = append(allCards, strings.Repeat(" ", cardWidth))
		}
		allCards = append(allCards, cardLines...)
	}

	return allCards, finalCardWidth
}

func renderCardSection(section CardSection) {
	leftCards, leftWidth := processCardConfigs(section.Left)
	rightCards, _ := processCardConfigs(section.Right)
	printLeftRight(leftCards, rightCards, gapX, leftWidth)
}

func render(p *DisplayPayload) {
	fields, fieldsWidth := fieldsStr(p.Heading, p.Stats)
	langLimit := len(fields)
	langGraph, langWidth := graphStr(p.Languages, langLimit)

	// FIXME: This is very approximative. Use a smarter and dynamic threshold instead.
	shrink := getTerminalCols() < 100

	if p.Full {
		projectsLines, projectsWidth := graphStr(p.Projects, 0)
		categoriesLines, categoriesWidth := graphStr(p.Categories, 0)
		machinesLines, machinesWidth := graphStr(p.Machines, 0)
		editorsLines, editorsWidth := graphStr(p.Editors, 0)
		osLines, osWidth := graphStr(p.OperatingSystems, 0)
		entitiesLines, entitiesWidth := graphStr(p.Entities, 5)
		var fullSection CardSection
		if !shrink {
			fullSection = CardSection{
				Left: []CardConfig{
					{Title: "Languages", Lines: langGraph, Width: langWidth},
					{Title: "Projects", Lines: projectsLines, Width: projectsWidth},
					{Title: "Categories", Lines: categoriesLines, Width: categoriesWidth},
					{Title: "Entities", Lines: entitiesLines, Width: entitiesWidth},
				},
				Right: []CardConfig{
					{Title: "Stats", Lines: fields, Width: fieldsWidth},
					{Title: "Editors", Lines: editorsLines, Width: editorsWidth},
					{Title: "Operating Systems", Lines: osLines, Width: osWidth},
					{Title: "Machines", Lines: machinesLines, Width: machinesWidth},
				},
			}
		} else {
			fullSection = CardSection{
				Left: []CardConfig{
					{Title: "Languages", Lines: langGraph, Width: langWidth},
					{Title: "Stats", Lines: fields, Width: fieldsWidth},
					{Title: "Projects", Lines: projectsLines, Width: projectsWidth},
					{Title: "Categories", Lines: categoriesLines, Width: categoriesWidth},
					{Title: "Editors", Lines: editorsLines, Width: editorsWidth},
					{Title: "Entities", Lines: entitiesLines, Width: entitiesWidth},
					{Title: "Operating Systems", Lines: osLines, Width: osWidth},
					{Title: "Machines", Lines: machinesLines, Width: machinesWidth},
				},
				Right: []CardConfig{},
			}
		}
		renderCardSection(fullSection)
	} else {
		langGraphCard, langWidth := cardify(langGraph, "Languages", langWidth)
		if shrink {
			printStrs(langGraphCard)
			printStrs(fields)
		} else {
			printLeftRight(langGraphCard, fields, 2, langWidth)
		}
	}
}

func formatRangeHeading(rangeStr string) string {
	lower := strings.ToLower(strings.TrimSpace(rangeStr))
	fmtRangeMap := map[string]string{
		"today":         "Today",
		"yesterday":     "Yesterday",
		"last_7_days":   "Last 7 days",
		"last_30_days":  "Last 30 days",
		"last_6_months": "Last 6 months",
		"last_year":     "Last year",
		"all_time":      "All time",
	}
	if val, exists := fmtRangeMap[lower]; exists {
		return val
	}
	return strings.ToUpper(lower[:1]) + lower[1:]
}

func fieldsStr(heading string, stats []Field) ([]string, int) {
	if len(stats) == 0 {
		return []string{}, 0
	}

	maxKeyLength := 0
	for _, kv := range stats {
		maxKeyLength = max(maxKeyLength, len(kv.Key))
	}

	maxWidth := len(heading)
	for _, kv := range stats {
		lineWidth := maxKeyLength + 2 + len(kv.Val)
		maxWidth = max(maxWidth, lineWidth)
	}

	output := make([]string, 0, len(stats)+2)

	headingSplit := strings.Split(heading, "(")
	headingPadded := fmt.Sprintf("%-*s", maxWidth, heading)
	headingLine := Clr.BoldBlue + headingPadded[:len(headingSplit[0])] + Clr.Reset
	if len(headingSplit) > 1 {
		remaining := headingPadded[len(headingSplit[0]):]
		headingLine += Clr.Blue + remaining + Clr.Reset
	}
	output = append(output, headingLine)

	separatorLine := strings.Repeat("-", maxWidth)
	output = append(output, separatorLine)

	for _, kv := range stats {
		rawLine := fmt.Sprintf("%-*s%s", maxKeyLength+2, kv.Key, kv.Val)
		paddedLine := fmt.Sprintf("%-*s", maxWidth, rawLine)
		styledLine := Clr.BoldBlue + paddedLine[:maxKeyLength+2] + Clr.Reset + paddedLine[maxKeyLength+2:]
		output = append(output, styledLine)
	}

	return output, maxWidth
}

func printStrs(strs []string) {
	for _, str := range strs {
		fmt.Println(str)
	}
}

func printLeftRight(left, right []string, spacing, _ int) {
	space := strings.Repeat(" ", spacing)

	leftWidth := getMaxWidth(left)
	rightWidth := getMaxWidth(right)

	maxHeight := max(len(left), len(right))

	for i := range maxHeight {
		var l, r string

		if i < len(left) {
			l = padToWidth(left[i], leftWidth)
		} else {
			l = strings.Repeat(" ", leftWidth)
		}

		if i < len(right) {
			r = padToWidth(right[i], rightWidth)
		} else {
			r = ""
		}

		fmt.Println(l + space + r)
	}
}

func getTerminalCols() int {
	const fallback = 9999
	var sizeStr string
	switch runtime.GOOS {
	case "linux":
		out, err := exec.Command("stty", "-F", "/dev/tty", "size").Output()
		if err != nil || len(out) == 0 {
			return fallback
		}
		sizeStr = strings.TrimSpace(string(out))
	case "darwin":
		out, err := exec.Command("sh", "-c", "stty size < /dev/tty").Output()
		if err != nil || len(out) == 0 {
			return fallback
		}
		sizeStr = strings.TrimSpace(string(out))
	default:
		return fallback
	}

	size := strings.Split(sizeStr, " ")
	if len(size) < 2 {
		return fallback
	}
	colStr := size[1]
	if width, err := strconv.Atoi(strings.TrimSpace(string(colStr))); err == nil {
		return width
	}
	return fallback
}

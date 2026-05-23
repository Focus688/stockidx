// Package output handles terminal and JSON formatting for index data.
package output

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Focus688/stockidx/internal/model"
)

// Options controls output formatting behavior.
type Options struct {
	JSON    bool // force JSON output
	Summary bool // include summary row
}

// PrintIndices writes indices to stdout, auto-detecting terminal vs pipe.
func PrintIndices(indices []model.IndexData, opts Options) {
	summary := model.NewSummary(indices)

	if opts.JSON || !isTerminal() {
		printJSON(indices, summary)
		return
	}
	printTerminal(indices, summary)
}

// printTerminal renders a colored human-readable report.
func printTerminal(indices []model.IndexData, summary model.Summary) {
	for _, d := range indices {
		fmt.Printf("%s %s %s%10.2f%s  (%+.2f, %+.2f%%)\n",
			d.Direction(), d.Name, color(d.Change), d.Price, reset(),
			d.Change, d.ChangePct)
		fmt.Printf("  今开 %10.2f  昨收 %10.2f\n", d.Open, d.PrevClose)
		fmt.Printf("  最高 %10.2f  最低 %10.2f\n", d.High, d.Low)
		fmt.Printf("  成交量 %s  成交额 %s\n", formatVolume(d.Volume), formatAmount(d.Amount))
		fmt.Printf("  🕐 %s %s\n\n", d.Date, d.Time)
	}
	if len(indices) > 1 {
		fmt.Printf("📋 概况：%s\n", summary.String())
	}
}

// printJSON serializes data as JSON lines, one object per index.
func printJSON(indices []model.IndexData, summary model.Summary) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for _, d := range indices {
		_ = enc.Encode(d)
	}
	if len(indices) > 1 {
		_ = enc.Encode(summary)
	}
}

func formatVolume(v float64) string {
	switch {
	case v > 1e8:
		return fmt.Sprintf("%.2f亿手", v/1e8)
	case v > 1e4:
		return fmt.Sprintf("%.2f万手", v/1e4)
	default:
		return fmt.Sprintf("%.0f手", v)
	}
}

func formatAmount(v float64) string {
	switch {
	case v > 1e8:
		return fmt.Sprintf("%.2f亿", v/1e8)
	case v > 1e4:
		return fmt.Sprintf("%.2f万", v/1e4)
	default:
		return fmt.Sprintf("%.0f", v)
	}
}

func isTerminal() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (info.Mode()&os.ModeCharDevice) != 0
}

func color(change float64) string {
	if change > 0 {
		return "\033[32m"
	}
	if change < 0 {
		return "\033[31m"
	}
	return ""
}

func reset() string {
	return "\033[0m"
}

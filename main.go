// stockidx fetches A-share stock index data from Sina Finance
// and displays it in the terminal or as JSON.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Focus688/stockidx/internal/model"
	"github.com/Focus688/stockidx/internal/output"
	"github.com/Focus688/stockidx/internal/sina"
)

func main() {
	targets := getTargets()
	indices, errs := sina.FetchMany(context.Background(), sina.DefaultClient, targets)
	for _, err := range errs {
		fmt.Fprintf(os.Stderr, "⚠️  %v\n", err)
	}
	if len(indices) == 0 {
		os.Exit(1)
	}
	output.PrintIndices(indices, output.Options{})
}

// getTargets resolves command-line args to Sina index codes.
// Default: all 5 major indices.
func getTargets() []string {
	if len(os.Args) <= 1 {
		return []string{"sh000001", "sz399001", "sz399006", "sh000688", "sh000300"}
	}
	codes := make([]string, 0, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		if code, ok := model.ShortCodes[arg]; ok {
			codes = append(codes, code)
		} else {
			codes = append(codes, arg)
		}
	}
	return codes
}

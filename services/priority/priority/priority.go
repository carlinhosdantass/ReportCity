package priority

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var ErrInvalidReport = errors.New("invalid report")

type Report struct {
	Title        string
	Description  string
	Neighborhood string
	CategoryID   int64
}

type Signal struct {
	Name  string
	Score int
}

type Result struct {
	Level   string
	Score   int
	Signals []Signal
}

type Analyzer interface {
	Name() string
	Analyze(ctx context.Context, report Report) (int, error)
}

type Calculator struct {
	analyzers []Analyzer
}

func NewCalculator(analyzers ...Analyzer) *Calculator {
	return &Calculator{analyzers: analyzers}
}

func (c *Calculator) Calculate(ctx context.Context, report Report) (Result, error) {
	if strings.TrimSpace(report.Title) == "" || strings.TrimSpace(report.Description) == "" ||
		strings.TrimSpace(report.Neighborhood) == "" || report.CategoryID <= 0 {
		return Result{}, fmt.Errorf("%w: title, description, neighborhood and category are required", ErrInvalidReport)
	}

	signals := make([]Signal, len(c.analyzers))
	errorsByAnalyzer := make([]error, len(c.analyzers))
	var group sync.WaitGroup
	for index, analyzer := range c.analyzers {
		group.Add(1)
		go func() {
			defer group.Done()
			score, err := analyzer.Analyze(ctx, report)
			signals[index] = Signal{Name: analyzer.Name(), Score: clamp(score)}
			errorsByAnalyzer[index] = err
		}()
	}
	group.Wait()

	for index, err := range errorsByAnalyzer {
		if err != nil {
			return Result{}, fmt.Errorf("analyzer %s: %w", c.analyzers[index].Name(), err)
		}
	}

	total := 0
	for _, signal := range signals {
		total += signal.Score
	}
	total = clamp(total)
	return Result{Level: level(total), Score: total, Signals: signals}, nil
}

func clamp(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}

func level(score int) string {
	switch {
	case score >= 70:
		return "CRITICAL"
	case score >= 45:
		return "HIGH"
	case score >= 20:
		return "MEDIUM"
	default:
		return "LOW"
	}
}

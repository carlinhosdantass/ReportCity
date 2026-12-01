package priority

import (
	"context"
	"errors"
	"testing"
	"time"
)

type waitingAnalyzer struct {
	name  string
	delay time.Duration
	score int
}

func (a waitingAnalyzer) Name() string { return a.name }

func (a waitingAnalyzer) Analyze(ctx context.Context, _ Report) (int, error) {
	select {
	case <-time.After(a.delay):
		return a.score, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

var validReport = Report{Title: "Poste com risco", Description: "Risco de acidente", Neighborhood: "Centro", CategoryID: 1}

func TestCalculateAnalyzesSignalsConcurrently(t *testing.T) {
	calculator := NewCalculator(
		waitingAnalyzer{"one", 100 * time.Millisecond, 20},
		waitingAnalyzer{"two", 100 * time.Millisecond, 30},
	)
	start := time.Now()
	result, err := calculator.Calculate(context.Background(), validReport)
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 180*time.Millisecond {
		t.Fatalf("analyzers did not run concurrently: %v", elapsed)
	}
	if result.Level != "HIGH" || result.Score != 50 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestCalculateRespectsContextDeadline(t *testing.T) {
	calculator := NewCalculator(waitingAnalyzer{"slow", time.Second, 10})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := calculator.Calculate(ctx, validReport)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestCalculateRejectsInvalidReport(t *testing.T) {
	_, err := NewCalculator(DefaultAnalyzers()...).Calculate(context.Background(), Report{})
	if !errors.Is(err, ErrInvalidReport) {
		t.Fatalf("expected ErrInvalidReport, got %v", err)
	}
}

func TestDefaultAnalyzersCalculateCriticalPriority(t *testing.T) {
	result, err := NewCalculator(DefaultAnalyzers()...).Calculate(context.Background(), Report{
		Title:        "Risco urgente de acidente",
		Description:  "Avenida bloqueada perto do hospital",
		Neighborhood: "Centro",
		CategoryID:   1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Level != "CRITICAL" {
		t.Fatalf("expected CRITICAL, got %+v", result)
	}
}

package priority

import (
	"context"
	"fmt"
	"strings"
)

type KeywordAnalyzer struct {
	name     string
	keywords map[string]int
	text     func(Report) string
}

func (a KeywordAnalyzer) Name() string { return a.name }

func (a KeywordAnalyzer) Analyze(ctx context.Context, report Report) (int, error) {
	text := strings.ToLower(a.text(report))
	score := 0
	for keyword, weight := range a.keywords {
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("%s: %w", a.name, ctx.Err())
		default:
		}
		if strings.Contains(text, keyword) {
			score += weight
		}
	}
	return clamp(score), nil
}

func DefaultAnalyzers() []Analyzer {
	return []Analyzer{
		KeywordAnalyzer{
			name: "urgency",
			keywords: map[string]int{
				"risco": 25, "perigo": 25, "acidente": 35, "incêndio": 50,
				"incendio": 50, "desabamento": 50, "urgente": 30,
			},
			text: func(report Report) string { return report.Title + " " + report.Description },
		},
		KeywordAnalyzer{
			name: "impact",
			keywords: map[string]int{
				"bloqueada": 25, "sem acesso": 30, "alagamento": 35, "esgoto": 25,
				"energia": 20, "água": 20, "agua": 20,
			},
			text: func(report Report) string { return report.Description },
		},
		KeywordAnalyzer{
			name: "location",
			keywords: map[string]int{
				"hospital": 30, "escola": 20, "avenida": 15, "posto de saúde": 25,
			},
			text: func(report Report) string { return report.Description + " " + report.Neighborhood },
		},
	}
}

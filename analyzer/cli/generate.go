package cli

import (
	"errors"
	"fmt"

	"github.com/Naziks08/rfmth/analyzer"
)

// GoalSource описує джерело даних про результативність футбольних матчів.
type GoalSource interface {
	Generate(count int, competition string) ([]int, error)
	GenerateWithSeed(count int, competition string, seed int64) ([]int, error)
}

// GenerateReport генерує перевірену серію матчів і розраховує її статистику.
func GenerateReport(source GoalSource, count int, competition string, seed *int64) (analyzer.MatchReport, error) {
	if source == nil {
		return analyzer.MatchReport{}, errors.New("Помилка генератора: джерело даних не налаштовано.")
	}
	var rawGoals []int
	var err error
	if seed == nil {
		rawGoals, err = source.Generate(count, competition)
	} else {
		rawGoals, err = source.GenerateWithSeed(count, competition, *seed)
	}
	if err != nil {
		return analyzer.MatchReport{}, fmt.Errorf("Помилка генератора: %w", err)
	}
	if err := analyzer.ValidateRawGoals(rawGoals, count); err != nil {
		return analyzer.MatchReport{}, fmt.Errorf("Помилка даних: %w", err)
	}
	series, err := analyzer.NewMatchSeries(competition, rawGoals)
	if err != nil {
		return analyzer.MatchReport{}, fmt.Errorf("Помилка даних: %w", err)
	}
	report, err := series.Analyze()
	if err != nil {
		return analyzer.MatchReport{}, fmt.Errorf("Помилка аналізу: %w", err)
	}
	return report, nil
}

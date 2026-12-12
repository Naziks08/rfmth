package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/Naziks08/rfmth/analyzer"
	"github.com/Naziks08/rfmth/analyzer/dataset"
)

// GoalSource описує джерело даних про результативність футбольних матчів.
type GoalSource interface {
	Generate(count int, competition string) ([]int, error)
	GenerateWithSeed(count int, competition string, seed int64) ([]int, error)
}

// GenerateReport генерує перевірену серію матчів і розраховує її статистику.
func GenerateReport(source GoalSource, count int, competition string, seed *int64) (analyzer.MatchReport, error) {
	data, err := generateDataset(source, count, competition, seed)
	if err != nil {
		return analyzer.MatchReport{}, err
	}
	return data.Series.Analyze()
}

func generateDataset(source GoalSource, count int, competition string, seed *int64) (dataset.Dataset, error) {
	if source == nil {
		return dataset.Dataset{}, errors.New("Помилка генератора: джерело даних не налаштовано.")
	}
	var rawGoals []int
	var err error
	if seed == nil {
		rawGoals, err = source.Generate(count, competition)
	} else {
		rawGoals, err = source.GenerateWithSeed(count, competition, *seed)
	}
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("Помилка генератора: %w", err)
	}
	if err := analyzer.ValidateRawGoals(rawGoals, count); err != nil {
		return dataset.Dataset{}, fmt.Errorf("Помилка даних: %w", err)
	}
	series, err := analyzer.NewMatchSeries(competition, rawGoals)
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("Помилка даних: %w", err)
	}
	return dataset.Dataset{Series: series, AcquiredAt: time.Now().UTC(), Seed: seed}, nil
}

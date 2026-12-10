// Package analyzer містить предметну модель та логіку аналізу
// результативності футбольних матчів (варіант 18).
package analyzer

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// MinMatchCount задає мінімально допустиму кількість матчів у вибірці.
	MinMatchCount = 5
	// MaxMatchCount задає максимально допустиму кількість матчів у вибірці.
	MaxMatchCount = 100
	// MinMatchGoals задає мінімальну кількість голів у одному матчі.
	MinMatchGoals = 0
	// MaxMatchGoals задає максимальну кількість голів у одному матчі.
	MaxMatchGoals = 12
	// MaxCompetitionLen задає максимальну довжину назви турніру або ліги у символах.
	MaxCompetitionLen = 100
)

var (
	ErrNilSeries          = errors.New("набір матчів відсутній")
	ErrEmptyCompetition   = errors.New("назва турніру або ліги не може бути порожньою")
	ErrCompetitionTooLong = errors.New("назва турніру або ліги перевищує 100 символів")
	ErrInvalidMatchCount  = errors.New("кількість матчів має бути від 5 до 100")
	ErrEmptyGoals         = errors.New("набір матчів не може бути порожнім")
	ErrGoalsOutOfRange    = errors.New("кількість голів у матчі має бути в межах 0..12")
	ErrSeriesLimitReached = errors.New("досягнуто максимальну кількість матчів (100)")
	ErrCountMismatch      = errors.New("отримана кількість матчів не відповідає запитаній")
)

// MatchGoals подає кількість забитих голів в одному футбольному матчі.
type MatchGoals int

// Validate перевіряє, чи входить кількість голів у допустимий діапазон 0..12.
func (g MatchGoals) Validate() error {
	if g < MinMatchGoals || g > MaxMatchGoals {
		return fmt.Errorf("%w: %d", ErrGoalsOutOfRange, g)
	}
	return nil
}

// Category визначає предметну категорію результативності для матчу.
func (g MatchGoals) Category() GoalCategory {
	switch {
	case g == 0:
		return CategoryGoalless
	case g <= 2:
		return CategoryLow
	case g <= 4:
		return CategoryMedium
	default:
		return CategoryHigh
	}
}

// GoalCategory описує категорію результативності футбольного матчу.
type GoalCategory string

const (
	CategoryGoalless GoalCategory = "без голів"
	CategoryLow      GoalCategory = "низька результативність"
	CategoryMedium   GoalCategory = "середня"
	CategoryHigh     GoalCategory = "висока"
)

// OrderedCategories повертає перелік категорій у визначеному умовою порядку.
func OrderedCategories() []GoalCategory {
	return []GoalCategory{
		CategoryGoalless,
		CategoryLow,
		CategoryMedium,
		CategoryHigh,
	}
}

// MatchSeries інкапсулює перевірену послідовність результативності матчів певного турніру.
type MatchSeries struct {
	competition string
	goals       []MatchGoals
}

// NewMatchSeries перевіряє інваріанти вхідних даних та створює ізольовану копію серії матчів.
func NewMatchSeries(competition string, rawGoals []int) (MatchSeries, error) {
	cleanCompetition, err := ValidateCompetition(competition)
	if err != nil {
		return MatchSeries{}, err
	}
	if err := ValidateCount(len(rawGoals)); err != nil {
		return MatchSeries{}, err
	}

	copied := make([]MatchGoals, len(rawGoals))
	for i, raw := range rawGoals {
		goal := MatchGoals(raw)
		if err := goal.Validate(); err != nil {
			return MatchSeries{}, err
		}
		copied[i] = goal
	}

	return MatchSeries{
		competition: cleanCompetition,
		goals:       copied,
	}, nil
}

// Competition повертає очищену назву турніру або ліги.
func (s MatchSeries) Competition() string {
	return s.competition
}

// Count повертає кількість матчів у серії.
func (s MatchSeries) Count() int {
	return len(s.goals)
}

// Goals повертає незалежну копію зрізу кількостей голів.
func (s MatchSeries) Goals() []MatchGoals {
	copied := make([]MatchGoals, len(s.goals))
	copy(copied, s.goals)
	return copied
}

// Validate перевіряє інваріанти серії матчів (зокрема для нульового значення).
func (s MatchSeries) Validate() error {
	if _, err := ValidateCompetition(s.competition); err != nil {
		return err
	}
	if err := ValidateCount(len(s.goals)); err != nil {
		return err
	}
	for _, g := range s.goals {
		if err := g.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// AppendMatch додає результат ще одного матчу до наявної серії зі збереженням інваріантів.
func (s *MatchSeries) AppendMatch(goals int) error {
	if s == nil {
		return ErrNilSeries
	}
	if err := s.Validate(); err != nil {
		return err
	}
	if len(s.goals) >= MaxMatchCount {
		return ErrSeriesLimitReached
	}
	g := MatchGoals(goals)
	if err := g.Validate(); err != nil {
		return err
	}
	s.goals = append(s.goals, g)
	return nil
}

// ValidateCount перевіряє кількість матчів до виклику генератора або створення серії.
func ValidateCount(count int) error {
	if count < MinMatchCount || count > MaxMatchCount {
		return fmt.Errorf("%w: отримано %d", ErrInvalidMatchCount, count)
	}
	return nil
}

// ValidateCompetition очищає назву турніру або ліги через strings.TrimSpace та перевіряє обмеження довжини.
func ValidateCompetition(competition string) (string, error) {
	trimmed := strings.TrimSpace(competition)
	if trimmed == "" {
		return "", ErrEmptyCompetition
	}
	if utf8.RuneCountInString(trimmed) > MaxCompetitionLen {
		return "", fmt.Errorf("%w: отримано %d", ErrCompetitionTooLong, utf8.RuneCountInString(trimmed))
	}
	return trimmed, nil
}

// ValidateRawGoals перевіряє відповідність кількості та предметного діапазону отриманих від генератора значень.
func ValidateRawGoals(goals []int, expectedCount int) error {
	if len(goals) != expectedCount {
		return fmt.Errorf("%w: очікувалося %d, отримано %d", ErrCountMismatch, expectedCount, len(goals))
	}
	for _, raw := range goals {
		if err := MatchGoals(raw).Validate(); err != nil {
			return err
		}
	}
	return nil
}

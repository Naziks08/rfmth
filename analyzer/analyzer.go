package analyzer

import "slices"

// MatchStatistics містить основні числові характеристики серії матчів.
type MatchStatistics struct {
	Count   int
	Sum     int
	Min     MatchGoals
	Max     MatchGoals
	Average float64
}

// CategoryCount зберігає кількість матчів у певній категорії результативності.
type CategoryCount struct {
	Category GoalCategory
	Count    int
}

// DuplicateFrequency зберігає повторюване значення голів та частоту його появи.
type DuplicateFrequency struct {
	Goals MatchGoals
	Count int
}

// MatchReport подає повний детермінований результат аналізу серії футбольних матчів.
type MatchReport struct {
	Competition string
	Goals       []MatchGoals
	Stats       MatchStatistics
	Categories  []CategoryCount
	Duplicates  []DuplicateFrequency
}

// Analyze виконує повний аналіз серії матчів та повертає структурований звіт.
func (s MatchSeries) Analyze() (MatchReport, error) {
	if err := s.Validate(); err != nil {
		return MatchReport{}, err
	}

	stats, err := ComputeStatistics(s.goals)
	if err != nil {
		return MatchReport{}, err
	}

	categories, err := CountCategories(s.goals)
	if err != nil {
		return MatchReport{}, err
	}

	duplicates, err := FindDuplicates(s.goals)
	if err != nil {
		return MatchReport{}, err
	}

	return MatchReport{
		Competition: s.competition,
		Goals:       s.Goals(),
		Stats:       stats,
		Categories:  categories,
		Duplicates:  duplicates,
	}, nil
}

// ComputeStatistics обчислює кількість, суму, мінімум, максимум та не округлене середнє значення.
func ComputeStatistics(goals []MatchGoals) (MatchStatistics, error) {
	if len(goals) == 0 {
		return MatchStatistics{}, ErrEmptyGoals
	}
	if err := validateGoalsSlice(goals); err != nil {
		return MatchStatistics{}, err
	}

	minGoals := goals[0]
	maxGoals := goals[0]
	sum := 0
	for _, g := range goals {
		sum += int(g)
		if g < minGoals {
			minGoals = g
		}
		if g > maxGoals {
			maxGoals = g
		}
	}

	return MatchStatistics{
		Count:   len(goals),
		Sum:     sum,
		Min:     minGoals,
		Max:     maxGoals,
		Average: float64(sum) / float64(len(goals)),
	}, nil
}

// CountCategories підраховує кількість матчів за категоріями у визначеному умовою порядку.
func CountCategories(goals []MatchGoals) ([]CategoryCount, error) {
	if len(goals) == 0 {
		return nil, ErrEmptyGoals
	}
	if err := validateGoalsSlice(goals); err != nil {
		return nil, err
	}

	ordered := OrderedCategories()
	counts := make(map[GoalCategory]int, len(ordered))
	for _, g := range goals {
		counts[g.Category()]++
	}

	result := make([]CategoryCount, len(ordered))
	for i, cat := range ordered {
		result[i] = CategoryCount{
			Category: cat,
			Count:    counts[cat],
		}
	}
	return result, nil
}

// FindDuplicates знаходить повторювані значення голів та їх частоти у зростаючому порядку.
func FindDuplicates(goals []MatchGoals) ([]DuplicateFrequency, error) {
	if len(goals) == 0 {
		return nil, ErrEmptyGoals
	}
	if err := validateGoalsSlice(goals); err != nil {
		return nil, err
	}

	freq := make(map[MatchGoals]int)
	for _, g := range goals {
		freq[g]++
	}

	duplicateKeys := make([]MatchGoals, 0)
	for g, count := range freq {
		if count > 1 {
			duplicateKeys = append(duplicateKeys, g)
		}
	}
	slices.Sort(duplicateKeys)

	result := make([]DuplicateFrequency, len(duplicateKeys))
	for i, g := range duplicateKeys {
		result[i] = DuplicateFrequency{
			Goals: g,
			Count: freq[g],
		}
	}
	return result, nil
}

func validateGoalsSlice(goals []MatchGoals) error {
	for _, g := range goals {
		if err := g.Validate(); err != nil {
			return err
		}
	}
	return nil
}

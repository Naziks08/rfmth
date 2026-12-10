package analyzer_test

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/Naziks08/rfmth/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/footballgoals"
)

func TestMatchSeriesAnalyze_TableDriven(t *testing.T) {
	tests := []struct {
		name           string
		competition    string
		rawGoals       []int
		wantErr        error
		wantStats      analyzer.MatchStatistics
		wantCategories []analyzer.CategoryCount
		wantDuplicates []analyzer.DuplicateFrequency
	}{
		{
			name:        "valid static dataset with duplicates and exact float average",
			competition: "  УПЛ  ",
			// sum = 0 + 1 + 1 + 2 + 3 + 4 = 11; avg = 11/6 = 1.8333333333333333
			rawGoals: []int{0, 1, 1, 2, 3, 4},
			wantStats: analyzer.MatchStatistics{
				Count:   6,
				Sum:     11,
				Min:     0,
				Max:     4,
				Average: 11.0 / 6.0,
			},
			wantCategories: []analyzer.CategoryCount{
				{Category: analyzer.CategoryGoalless, Count: 1},
				{Category: analyzer.CategoryLow, Count: 3},
				{Category: analyzer.CategoryMedium, Count: 2},
				{Category: analyzer.CategoryHigh, Count: 0},
			},
			wantDuplicates: []analyzer.DuplicateFrequency{
				{Goals: 1, Count: 2},
			},
		},
		{
			name:        "category boundaries without duplicates",
			competition: "Кубок України",
			// Boundaries: 0 (goalless), 1 & 2 (low), 3 & 4 (medium), 5 & 12 (high)
			// sum = 0+1+2+3+4+5+12 = 27; avg = 27/7
			rawGoals: []int{0, 1, 2, 3, 4, 5, 12},
			wantStats: analyzer.MatchStatistics{
				Count:   7,
				Sum:     27,
				Min:     0,
				Max:     12,
				Average: 27.0 / 7.0,
			},
			wantCategories: []analyzer.CategoryCount{
				{Category: analyzer.CategoryGoalless, Count: 1},
				{Category: analyzer.CategoryLow, Count: 2},
				{Category: analyzer.CategoryMedium, Count: 2},
				{Category: analyzer.CategoryHigh, Count: 2},
			},
			wantDuplicates: []analyzer.DuplicateFrequency{},
		},
		{
			name:        "multiple duplicates sorted in ascending goal order",
			competition: "Серія А",
			// sum = 5+0+2+5+0+2+5 = 19; avg = 19/7
			rawGoals: []int{5, 0, 2, 5, 0, 2, 5},
			wantStats: analyzer.MatchStatistics{
				Count:   7,
				Sum:     19,
				Min:     0,
				Max:     5,
				Average: 19.0 / 7.0,
			},
			wantCategories: []analyzer.CategoryCount{
				{Category: analyzer.CategoryGoalless, Count: 2},
				{Category: analyzer.CategoryLow, Count: 2},
				{Category: analyzer.CategoryMedium, Count: 0},
				{Category: analyzer.CategoryHigh, Count: 3},
			},
			wantDuplicates: []analyzer.DuplicateFrequency{
				{Goals: 0, Count: 2},
				{Goals: 2, Count: 2},
				{Goals: 5, Count: 3},
			},
		},
		{
			name:        "empty slice rejected",
			competition: "УПЛ",
			rawGoals:    nil,
			wantErr:     analyzer.ErrInvalidMatchCount,
		},
		{
			name:        "insufficient count below 5 rejected",
			competition: "УПЛ",
			rawGoals:    []int{1, 2, 3, 4},
			wantErr:     analyzer.ErrInvalidMatchCount,
		},
		{
			name:        "count above 100 rejected",
			competition: "УПЛ",
			rawGoals:    make([]int, 101),
			wantErr:     analyzer.ErrInvalidMatchCount,
		},
		{
			name:        "negative goals out of range rejected",
			competition: "УПЛ",
			rawGoals:    []int{0, 1, -1, 3, 4},
			wantErr:     analyzer.ErrGoalsOutOfRange,
		},
		{
			name:        "goals above 12 out of range rejected",
			competition: "УПЛ",
			rawGoals:    []int{0, 1, 13, 3, 4},
			wantErr:     analyzer.ErrGoalsOutOfRange,
		},
		{
			name:        "empty competition after trim rejected",
			competition: "   \t ",
			rawGoals:    []int{0, 1, 2, 3, 4},
			wantErr:     analyzer.ErrEmptyCompetition,
		},
		{
			name:        "competition exceeding 100 runes rejected",
			competition: strings.Repeat("А", 101),
			rawGoals:    []int{0, 1, 2, 3, 4},
			wantErr:     analyzer.ErrCompetitionTooLong,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := analyzer.NewMatchSeries(tc.competition, tc.rawGoals)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("NewMatchSeries() error = %v, want errors.Is(_, %v)", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewMatchSeries() unexpected error = %v", err)
			}

			report, err := series.Analyze()
			if err != nil {
				t.Fatalf("Analyze() unexpected error = %v", err)
			}

			if report.Stats.Count != tc.wantStats.Count {
				t.Errorf("Stats.Count = %d, want %d", report.Stats.Count, tc.wantStats.Count)
			}
			if report.Stats.Sum != tc.wantStats.Sum {
				t.Errorf("Stats.Sum = %d, want %d", report.Stats.Sum, tc.wantStats.Sum)
			}
			if report.Stats.Min != tc.wantStats.Min {
				t.Errorf("Stats.Min = %d, want %d", report.Stats.Min, tc.wantStats.Min)
			}
			if report.Stats.Max != tc.wantStats.Max {
				t.Errorf("Stats.Max = %d, want %d", report.Stats.Max, tc.wantStats.Max)
			}
			if math.Abs(report.Stats.Average-tc.wantStats.Average) > 1e-12 {
				t.Errorf("Stats.Average = %.15f, want %.15f", report.Stats.Average, tc.wantStats.Average)
			}
			if !reflect.DeepEqual(report.Categories, tc.wantCategories) {
				t.Errorf("Categories = %+v, want %+v", report.Categories, tc.wantCategories)
			}
			if !reflect.DeepEqual(report.Duplicates, tc.wantDuplicates) {
				t.Errorf("Duplicates = %+v, want %+v", report.Duplicates, tc.wantDuplicates)
			}
		})
	}
}

func TestMatchSeries_InvariantsAndIsolation(t *testing.T) {
	input := []int{0, 2, 4, 5, 12}
	series, err := analyzer.NewMatchSeries("  Прем'єр ліга ", input)
	if err != nil {
		t.Fatalf("NewMatchSeries() unexpected error = %v", err)
	}

	if got, want := series.Competition(), "Прем'єр ліга"; got != want {
		t.Errorf("Competition() = %q, want %q", got, want)
	}

	// Mutating caller slice must not affect MatchSeries.
	input[0] = 99
	if got := series.Goals()[0]; got != 0 {
		t.Errorf("Goals()[0] after mutating input = %d, want 0", got)
	}

	// Mutating returned Goals() slice must not affect MatchSeries.
	exported := series.Goals()
	exported[1] = 88
	if got := series.Goals()[1]; got != 2 {
		t.Errorf("Goals()[1] after mutating exported copy = %d, want 2", got)
	}

	// Pointer receiver AppendMatch mutates original series and checks invariants.
	if err := series.AppendMatch(3); err != nil {
		t.Fatalf("AppendMatch(3) unexpected error = %v", err)
	}
	if got, want := series.Count(), 6; got != want {
		t.Errorf("Count() after AppendMatch(3) = %d, want %d", got, want)
	}

	// Failed AppendMatch must keep old state intact.
	if err := series.AppendMatch(13); !errors.Is(err, analyzer.ErrGoalsOutOfRange) {
		t.Fatalf("AppendMatch(13) error = %v, want %v", err, analyzer.ErrGoalsOutOfRange)
	}
	if got, want := series.Count(), 6; got != want {
		t.Errorf("Count() after failed AppendMatch(13) = %d, want %d", got, want)
	}

	// Zero-value and nil pointer handling must return errors without panic.
	var zero analyzer.MatchSeries
	if err := zero.Validate(); !errors.Is(err, analyzer.ErrEmptyCompetition) {
		t.Errorf("zero.Validate() error = %v, want %v", err, analyzer.ErrEmptyCompetition)
	}

	var missing *analyzer.MatchSeries
	if err := missing.AppendMatch(1); !errors.Is(err, analyzer.ErrNilSeries) {
		t.Errorf("missing.AppendMatch(1) error = %v, want %v", err, analyzer.ErrNilSeries)
	}
}

func TestValidateCountAndCompetitionBoundaries(t *testing.T) {
	if err := analyzer.ValidateCount(4); !errors.Is(err, analyzer.ErrInvalidMatchCount) {
		t.Errorf("ValidateCount(4) = %v, want %v", err, analyzer.ErrInvalidMatchCount)
	}
	if err := analyzer.ValidateCount(5); err != nil {
		t.Errorf("ValidateCount(5) = %v, want nil", err)
	}
	if err := analyzer.ValidateCount(100); err != nil {
		t.Errorf("ValidateCount(100) = %v, want nil", err)
	}
	if err := analyzer.ValidateCount(101); !errors.Is(err, analyzer.ErrInvalidMatchCount) {
		t.Errorf("ValidateCount(101) = %v, want %v", err, analyzer.ErrInvalidMatchCount)
	}

	exact100Runes := strings.Repeat("Ї", 100)
	if got, err := analyzer.ValidateCompetition(exact100Runes); err != nil || got != exact100Runes {
		t.Errorf("ValidateCompetition(100 Cyrillic runes) = (%q, %v), want valid", got, err)
	}
	if _, err := analyzer.ValidateCompetition(strings.Repeat("Ї", 101)); !errors.Is(err, analyzer.ErrCompetitionTooLong) {
		t.Errorf("ValidateCompetition(101 Cyrillic runes) = %v, want %v", err, analyzer.ErrCompetitionTooLong)
	}
}

func TestComputeStatistics_EmptyAndOutOfRange(t *testing.T) {
	if _, err := analyzer.ComputeStatistics(nil); !errors.Is(err, analyzer.ErrEmptyGoals) {
		t.Errorf("ComputeStatistics(nil) error = %v, want %v", err, analyzer.ErrEmptyGoals)
	}
	if _, err := analyzer.CountCategories(nil); !errors.Is(err, analyzer.ErrEmptyGoals) {
		t.Errorf("CountCategories(nil) error = %v, want %v", err, analyzer.ErrEmptyGoals)
	}
	if _, err := analyzer.FindDuplicates(nil); !errors.Is(err, analyzer.ErrEmptyGoals) {
		t.Errorf("FindDuplicates(nil) error = %v, want %v", err, analyzer.ErrEmptyGoals)
	}
	if _, err := analyzer.ComputeStatistics([]analyzer.MatchGoals{0, -1}); !errors.Is(err, analyzer.ErrGoalsOutOfRange) {
		t.Errorf("ComputeStatistics([0, -1]) error = %v, want %v", err, analyzer.ErrGoalsOutOfRange)
	}
}

func TestFootballGoalsIntegration_FixedSeed(t *testing.T) {
	const (
		count   = 10
		subject = "УПЛ"
		seed    = int64(42)
	)

	first, err := footballgoals.GenerateWithSeed(count, subject, seed)
	if err != nil {
		t.Fatalf("GenerateWithSeed() unexpected error = %v", err)
	}
	second, err := footballgoals.GenerateWithSeed(count, subject, seed)
	if err != nil {
		t.Fatalf("GenerateWithSeed() second call unexpected error = %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("GenerateWithSeed() not deterministic: %v != %v", first, second)
	}

	if err := analyzer.ValidateRawGoals(first, count); err != nil {
		t.Fatalf("ValidateRawGoals() unexpected error = %v", err)
	}

	series, err := analyzer.NewMatchSeries(subject, first)
	if err != nil {
		t.Fatalf("NewMatchSeries() unexpected error = %v", err)
	}
	report, err := series.Analyze()
	if err != nil {
		t.Fatalf("Analyze() unexpected error = %v", err)
	}
	if report.Stats.Count != count {
		t.Errorf("report.Stats.Count = %d, want %d", report.Stats.Count, count)
	}
}

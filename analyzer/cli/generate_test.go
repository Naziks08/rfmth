package cli

import (
	"errors"
	"strings"
	"testing"
)

type stubGoalSource struct {
	values      []int
	err         error
	calledSeed  bool
	usedSeed    int64
	calledCount int
	calledSubj  string
}

func (s *stubGoalSource) Generate(count int, competition string) ([]int, error) {
	s.calledSeed = false
	s.calledCount = count
	s.calledSubj = competition
	return s.values, s.err
}

func (s *stubGoalSource) GenerateWithSeed(count int, competition string, seed int64) ([]int, error) {
	s.calledSeed = true
	s.usedSeed = seed
	s.calledCount = count
	s.calledSubj = competition
	return s.values, s.err
}

func TestGenerateReport(t *testing.T) {
	zero := int64(0)
	for _, seed := range []*int64{nil, &zero} {
		source := &stubGoalSource{values: []int{0, 1, 2, 3, 5}}
		report, err := GenerateReport(source, 5, "УПЛ", seed)
		if err != nil {
			t.Fatal(err)
		}
		if source.calledSubj != "УПЛ" || source.calledCount != 5 {
			t.Errorf("unexpected generator arguments: %+v", source)
		}
		if source.calledSeed != (seed != nil) || (seed != nil && source.usedSeed != *seed) {
			t.Errorf("unexpected seed: %+v", source)
		}
		if report.Stats.Sum != 11 {
			t.Errorf("sum = %d, want 11", report.Stats.Sum)
		}
	}
}

func TestGenerateReportRejectsBadData(t *testing.T) {
	for _, tc := range []struct {
		source GoalSource
		want   string
	}{
		{nil, "джерело даних не налаштовано"},
		{&stubGoalSource{err: errors.New("збій генератора")}, "Помилка генератора: збій генератора"},
		{&stubGoalSource{values: []int{0, 1, 2}}, "не відповідає запитаній"},
		{&stubGoalSource{values: []int{0, 1, 15, 3, 4}}, "0..12"},
	} {
		if _, err := GenerateReport(tc.source, 5, "УПЛ", nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("got %v, want %q", err, tc.want)
		}
	}
}

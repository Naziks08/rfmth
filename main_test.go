package main

import (
	"bytes"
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

func TestInteractiveRun(t *testing.T) {
	var stdout, stderr bytes.Buffer
	source := &stubGoalSource{values: []int{0, 1, 2, 3, 4, 5}}
	input := strings.NewReader("abc\r\n4\r\n101\r\n6\r\n  \r\n  Перша ліга  ")
	if code := run(nil, input, &stdout, &stderr, source); code != exitSuccess {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if source.calledCount != 6 || source.calledSubj != "Перша ліга" || source.calledSeed {
		t.Fatalf("unexpected generator call: %+v", source)
	}
	if count := strings.Count(stdout.String(), "Введіть кількість матчів"); count != 4 {
		t.Errorf("count prompts = %d, want 4", count)
	}
	if count := strings.Count(stdout.String(), "Введіть турнір або лігу"); count != 2 {
		t.Errorf("league prompts = %d, want 2", count)
	}
	if !strings.HasPrefix(stdout.String(), "Лабораторна робота №3, варіант 18\nРезультативність футбольних матчів\n") {
		t.Errorf("missing interactive title: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "\nТурнір або ліга: Перша ліга\nОтриманий ряд: [0 1 2 3 4 5] голів\nКількість: 6\nСума: 15\nМінімум: 0\nМаксимум: 5\nСереднє: 2.50\nКатегорії у визначеному порядку:") {
		t.Errorf("unexpected interactive report: %q", stdout.String())
	}
}

func TestInteractiveInputEndsEarly(t *testing.T) {
	for _, input := range []string{"", "5\n"} {
		var stderr bytes.Buffer
		source := &stubGoalSource{}
		if code := run(nil, strings.NewReader(input), &bytes.Buffer{}, &stderr, source); code != exitUsageErr {
			t.Errorf("input %q: exit code = %d, want %d", input, code, exitUsageErr)
		}
		if source.calledCount != 0 || !strings.Contains(stderr.String(), "Введення завершено") {
			t.Errorf("input %q: generator count = %d, stderr = %q", input, source.calledCount, stderr.String())
		}
	}
}

func TestRunCLI_TableDriven(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		source         *stubGoalSource
		wantCode       int
		wantStdoutPart string
		wantStderrPart string
		wantSeedCalled bool
		wantSeedValue  int64
	}{
		{
			name:           "help subcommand",
			args:           []string{"help"},
			source:         &stubGoalSource{},
			wantCode:       exitSuccess,
			wantStdoutPart: "Наскрізний варіант: № 18",
		},
		{
			name:           "help after leading separator",
			args:           []string{"--", "help"},
			source:         &stubGoalSource{},
			wantCode:       exitSuccess,
			wantStdoutPart: "Наскрізний варіант: № 18",
		},
		{
			name:           "leading separator without a subcommand",
			args:           []string{"--"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "не вказано підкоманду",
		},
		{
			name:           "analyze help flag",
			args:           []string{"analyze", "-h"},
			source:         &stubGoalSource{},
			wantCode:       exitSuccess,
			wantStdoutPart: "--count",
		},
		{
			name:           "extra argument after short analyze help",
			args:           []string{"analyze", "-h", "extra"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "зайві",
		},
		{
			name:           "unknown flag after long analyze help",
			args:           []string{"analyze", "--help", "--unknown"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "зайві",
		},
		{
			name:           "version subcommand",
			args:           []string{"version"},
			source:         &stubGoalSource{},
			wantCode:       exitSuccess,
			wantStdoutPart: "Варіант 18",
		},
		{
			name:           "valid analyze without seed",
			args:           []string{"analyze", "--count", "5", "--subject", "Прем'єр ліга"},
			source:         &stubGoalSource{values: []int{0, 1, 2, 3, 5}},
			wantCode:       exitSuccess,
			wantStdoutPart: "Турнір або ліга: Прем'єр ліга",
			wantSeedCalled: false,
		},
		{
			name:           "valid analyze with explicit seed 0",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ", "--seed", "0"},
			source:         &stubGoalSource{values: []int{0, 1, 2, 3, 5}},
			wantCode:       exitSuccess,
			wantStdoutPart: "Кількість матчів: 5",
			wantSeedCalled: true,
			wantSeedValue:  0,
		},
		{
			name:           "subject starting with dash using equals syntax",
			args:           []string{"analyze", "--count=5", "--subject=-cup"},
			source:         &stubGoalSource{values: []int{0, 1, 2, 3, 5}},
			wantCode:       exitSuccess,
			wantStdoutPart: "Турнір або ліга: -cup",
		},
		{
			name:           "unknown subcommand",
			args:           []string{"export"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "невідома підкоманда",
		},
		{
			name:           "unknown flag",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ", "--unknown"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "Помилка параметрів analyze",
		},
		{
			name:           "extra positional argument",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ", "extra"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "зайві позиційні аргументи",
		},
		{
			name:           "missing count",
			args:           []string{"analyze", "--subject", "УПЛ"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "--count не задано",
		},
		{
			name:           "count below minimum",
			args:           []string{"analyze", "--count", "4", "--subject", "УПЛ"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "від 5 до 100",
		},
		{
			name:           "count above maximum",
			args:           []string{"analyze", "--count", "101", "--subject", "УПЛ"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "від 5 до 100",
		},
		{
			name:           "count zero",
			args:           []string{"analyze", "--count", "0", "--subject", "УПЛ"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "від 5 до 100",
		},
		{
			name:           "negative count",
			args:           []string{"analyze", "--count", "-3", "--subject", "УПЛ"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "від 5 до 100",
		},
		{
			name:           "non-numeric count",
			args:           []string{"analyze", "--count", "abc", "--subject", "УПЛ"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "Помилка параметрів analyze",
		},
		{
			name:           "missing subject",
			args:           []string{"analyze", "--count", "5"},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "--subject не задано",
		},
		{
			name:           "whitespace subject",
			args:           []string{"analyze", "--count", "5", "--subject", "   "},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "порожньою",
		},
		{
			name:           "too long subject",
			args:           []string{"analyze", "--count", "5", "--subject", strings.Repeat("Z", 101)},
			source:         &stubGoalSource{},
			wantCode:       exitUsageErr,
			wantStderrPart: "перевищує 100",
		},
		{
			name:           "generator returns error",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ"},
			source:         &stubGoalSource{err: errors.New("збій генератора")},
			wantCode:       exitDataErr,
			wantStderrPart: "Помилка генератора: збій генератора",
		},
		{
			name:           "generator returns mismatched count",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ"},
			source:         &stubGoalSource{values: []int{0, 1, 2}},
			wantCode:       exitDataErr,
			wantStderrPart: "не відповідає запитаній",
		},
		{
			name:           "generator returns out of range value",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ"},
			source:         &stubGoalSource{values: []int{0, 1, 15, 3, 4}},
			wantCode:       exitDataErr,
			wantStderrPart: "0..12",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			gotCode := run(tc.args, strings.NewReader(""), &stdout, &stderr, tc.source)

			if gotCode != tc.wantCode {
				t.Errorf("exit code = %d, want %d (stdout=%q, stderr=%q)", gotCode, tc.wantCode, stdout.String(), stderr.String())
			}

			if tc.wantStdoutPart != "" {
				if !strings.Contains(stdout.String(), tc.wantStdoutPart) {
					t.Errorf("stdout missing %q; got %q", tc.wantStdoutPart, stdout.String())
				}
				if stderr.Len() != 0 {
					t.Errorf("expected empty stderr on success, got %q", stderr.String())
				}
			}

			if tc.wantStderrPart != "" {
				if !strings.Contains(stderr.String(), tc.wantStderrPart) {
					t.Errorf("stderr missing %q; got %q", tc.wantStderrPart, stderr.String())
				}
				if stdout.Len() != 0 {
					t.Errorf("expected empty stdout on error, got %q", stdout.String())
				}
			}

			if tc.wantCode == exitSuccess {
				if tc.source.calledSeed != tc.wantSeedCalled {
					t.Errorf("calledSeed = %v, want %v", tc.source.calledSeed, tc.wantSeedCalled)
				}
				if tc.wantSeedCalled && tc.source.usedSeed != tc.wantSeedValue {
					t.Errorf("usedSeed = %d, want %d", tc.source.usedSeed, tc.wantSeedValue)
				}
			}
		})
	}
}

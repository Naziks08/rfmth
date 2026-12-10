package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/footballgoals"
)

func TestCommandLine(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "rfmth.exe")
	build := exec.Command("go", "build", "-o", executable, ".")
	build.Dir = filepath.Join("..", "..")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	invoke := func(t *testing.T, input string, args ...string) (int, string, string) {
		t.Helper()
		cmd := exec.Command(executable, args...)
		cmd.Stdin = strings.NewReader(input)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatal(err)
		}
		return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
	}
	tests := []struct {
		name           string
		args           []string
		wantCode       int
		wantStdoutPart string
		wantStderrPart string
	}{
		{
			name:           "help subcommand",
			args:           []string{"help"},
			wantCode:       0,
			wantStdoutPart: "Наскрізний варіант: № 18",
		},
		{
			name:           "help after leading separator",
			args:           []string{"--", "help"},
			wantCode:       0,
			wantStdoutPart: "Наскрізний варіант: № 18",
		},
		{
			name:           "leading separator without a subcommand",
			args:           []string{"--"},
			wantCode:       2,
			wantStderrPart: "не вказано підкоманду",
		},
		{
			name:           "analyze help flag",
			args:           []string{"analyze", "-h"},
			wantCode:       0,
			wantStdoutPart: "--count",
		},
		{
			name:           "version subcommand",
			args:           []string{"version"},
			wantCode:       0,
			wantStdoutPart: "Варіант 18",
		},
		{
			name:           "valid analyze without seed",
			args:           []string{"analyze", "--count", "5", "--subject", "Прем'єр ліга"},
			wantCode:       0,
			wantStdoutPart: "Турнір або ліга: Прем'єр ліга",
		},
		{
			name:           "valid analyze with explicit seed 0",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ", "--seed", "0"},
			wantCode:       0,
			wantStdoutPart: "Кількість матчів: 5",
		},
		{
			name:           "subject starting with dash using equals syntax",
			args:           []string{"analyze", "--count=5", "--subject=-cup"},
			wantCode:       0,
			wantStdoutPart: "Турнір або ліга: -cup",
		},
		{
			name:           "unknown subcommand",
			args:           []string{"export"},
			wantCode:       2,
			wantStderrPart: "невідома підкоманда",
		},
		{
			name:           "unknown flag",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ", "--unknown"},
			wantCode:       2,
			wantStderrPart: "Помилка параметрів analyze",
		},
		{
			name:           "extra positional argument",
			args:           []string{"analyze", "--count", "5", "--subject", "УПЛ", "extra"},
			wantCode:       2,
			wantStderrPart: "зайві позиційні аргументи",
		},
		{
			name:           "missing count",
			args:           []string{"analyze", "--subject", "УПЛ"},
			wantCode:       2,
			wantStderrPart: "--count не задано",
		},
		{
			name:           "count below minimum",
			args:           []string{"analyze", "--count", "4", "--subject", "УПЛ"},
			wantCode:       2,
			wantStderrPart: "від 5 до 100",
		},
		{
			name:           "count above maximum",
			args:           []string{"analyze", "--count", "101", "--subject", "УПЛ"},
			wantCode:       2,
			wantStderrPart: "від 5 до 100",
		},
		{
			name:           "count zero",
			args:           []string{"analyze", "--count", "0", "--subject", "УПЛ"},
			wantCode:       2,
			wantStderrPart: "від 5 до 100",
		},
		{
			name:           "negative count",
			args:           []string{"analyze", "--count", "-3", "--subject", "УПЛ"},
			wantCode:       2,
			wantStderrPart: "від 5 до 100",
		},
		{
			name:           "non-numeric count",
			args:           []string{"analyze", "--count", "abc", "--subject", "УПЛ"},
			wantCode:       2,
			wantStderrPart: "Помилка параметрів analyze",
		},
		{
			name:           "missing subject",
			args:           []string{"analyze", "--count", "5"},
			wantCode:       2,
			wantStderrPart: "--subject не задано",
		},
		{
			name:           "whitespace subject",
			args:           []string{"analyze", "--count", "5", "--subject", "   "},
			wantCode:       2,
			wantStderrPart: "порожньою",
		},
		{
			name:           "too long subject",
			args:           []string{"analyze", "--count", "5", "--subject", strings.Repeat("Z", 101)},
			wantCode:       2,
			wantStderrPart: "перевищує 100",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, out, diag := invoke(t, "", tc.args...)
			if code != tc.wantCode || !strings.Contains(out, tc.wantStdoutPart) || !strings.Contains(diag, tc.wantStderrPart) {
				t.Fatalf("code=%d, stdout=%q, stderr=%q", code, out, diag)
			}
			if code == 0 && diag != "" || code != 0 && out != "" {
				t.Errorf("unexpected output on the other stream: stdout=%q, stderr=%q", out, diag)
			}
		})
	}
	t.Run("explicit zero seed", func(t *testing.T) {
		want, err := footballgoals.GenerateWithSeed(20, "УПЛ", 0)
		if err != nil {
			t.Fatal(err)
		}
		code, out, diag := invoke(t, "", "--", "analyze", "--count", "20", "--subject", "УПЛ", "--seed", "0")
		if code != 0 || diag != "" || !strings.Contains(out, fmt.Sprint(want)) {
			t.Fatalf("code=%d, stdout=%q, stderr=%q", code, out, diag)
		}
	})
	t.Run("interactive retries and uses compact format", func(t *testing.T) {
		code, out, diag := invoke(t, "abc\r\n4\r\n101\r\n5\r\n  \r\n  Перша ліга  ")
		if code != 0 || strings.Count(out, "Введіть кількість матчів") != 4 || strings.Count(out, "Введіть турнір або лігу") != 2 {
			t.Fatalf("code=%d, stdout=%q, stderr=%q", code, out, diag)
		}
		for _, want := range []string{"Лабораторна робота №3, варіант 18", "Турнір або ліга: Перша ліга", "Кількість: 5\nСума: 15\nМінімум: 0\nМаксимум: 7\nСереднє: 3.00"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in %q", want, out)
			}
		}
	})
	t.Run("interactive input ends early", func(t *testing.T) {
		for _, input := range []string{"", "5\n"} {
			code, _, diag := invoke(t, input)
			if code != 2 || !strings.Contains(diag, "Введення завершено") {
				t.Errorf("input=%q, code=%d, stderr=%q", input, code, diag)
			}
		}
	})
}

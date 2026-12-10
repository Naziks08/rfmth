package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Naziks08/rfmth/analyzer"
	"github.com/Naziks08/rfmth/analyzer/cli"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/footballgoals"
)

const (
	appName    = "rfmth"
	appVersion = "1.0.0"

	exitSuccess  = 0
	exitDataErr  = 1
	exitUsageErr = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return runInteractive(stdin, stdout, stderr)
	}
	if args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка виклику: не вказано підкоманду (очікується analyze, help або version).")
		printShortUsage(stderr)
		return exitUsageErr
	}

	subcommand := args[0]
	rest := args[1:]

	switch subcommand {
	case "analyze":
		return runAnalyze(rest, stdout, stderr)
	case "help", "-h", "--help":
		if len(rest) > 0 {
			fmt.Fprintf(stderr, "Помилка аргументів: підкоманда %q не приймає додаткових параметрів: %v\n", subcommand, rest)
			return exitUsageErr
		}
		printRootHelp(stdout)
		return exitSuccess
	case "version":
		if len(rest) > 0 {
			fmt.Fprintf(stderr, "Помилка аргументів: підкоманда version не приймає додаткових параметрів: %v\n", rest)
			return exitUsageErr
		}
		fmt.Fprintf(stdout, "%s v%s — Варіант 18: Результативність футбольних матчів\n", appName, appVersion)
		return exitSuccess
	default:
		fmt.Fprintf(stderr, "Помилка виклику: невідома підкоманда %q.\n", subcommand)
		printShortUsage(stderr)
		return exitUsageErr
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		count   int
		subject string
		seed    int64
	)
	fs.IntVar(&count, "count", 0, "Кількість матчів (від 5 до 100, обов'язковий)")
	fs.StringVar(&subject, "subject", "", "Назва турніру або ліги (1..100 символів, обов'язковий)")
	fs.Int64Var(&seed, "seed", 0, "Фіксований seed для відтворюваної генерації (необов'язковий)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printAnalyzeHelp(stdout)
			return exitSuccess
		}
		fmt.Fprintf(stderr, "Помилка параметрів analyze: %v\n", err)
		printAnalyzeShortUsage(stderr)
		return exitUsageErr
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка параметрів: зайві позиційні аргументи: %v\n", fs.Args())
		printAnalyzeShortUsage(stderr)
		return exitUsageErr
	}

	var hasCount, hasSubject, hasSeed bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "count":
			hasCount = true
		case "subject":
			hasSubject = true
		case "seed":
			hasSeed = true
		}
	})

	if !hasCount {
		fmt.Fprintln(stderr, "Помилка аргументів: обов'язковий прапорець --count не задано (дозволено від 5 до 100).")
		return exitUsageErr
	}
	if err := analyzer.ValidateCount(count); err != nil {
		fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
		return exitUsageErr
	}

	if !hasSubject {
		fmt.Fprintln(stderr, "Помилка аргументів: обов'язковий прапорець --subject не задано.")
		return exitUsageErr
	}
	cleanSubject, err := analyzer.ValidateCompetition(subject)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
		return exitUsageErr
	}

	var selectedSeed *int64
	if hasSeed {
		selectedSeed = &seed
	}
	return analyze(count, cleanSubject, selectedSeed, stdout, stderr, cli.WriteReport)
}

func analyze(count int, competition string, seed *int64, stdout, stderr io.Writer, writeReport func(io.Writer, analyzer.MatchReport) error) int {
	report, err := cli.GenerateReport(footballGoalsSource{}, count, competition, seed)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitDataErr
	}

	if err := writeReport(stdout, report); err != nil {
		fmt.Fprintf(stderr, "Помилка виведення: %v\n", err)
		return exitDataErr
	}
	return exitSuccess
}

func printShortUsage(w io.Writer) {
	fmt.Fprintf(w, "Використання: %s [analyze|help|version] [прапорці]\n", appName)
	fmt.Fprintf(w, "Запустіть '%s help' або '%s analyze -h' для довідки.\n", appName, appName)
}

func printRootHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — CLI-аналізатор результативності футбольних матчів\n", appName)
	fmt.Fprintln(w, "Наскрізний варіант: № 18 — Результативність футбольних матчів")
	fmt.Fprintln(w, "Тип даних: int; одиниця: голи в матчі; діапазон: 0–12")
	fmt.Fprintln(w, "Категорії: 0 – без голів, 1–2 – низька результативність, 3–4 – середня, 5+ – висока")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  analyze   Згенерувати й проаналізувати серію футбольних матчів")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію утиліти та варіант")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Приклади:")
	fmt.Fprintln(w, "  go run .    (введіть кількість матчів і назву ліги в терміналі)")
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"УПЛ\"\n", appName)
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"УПЛ\" --seed 42\n", appName)
	fmt.Fprintf(w, "  go run . -- analyze --count 20 --subject \"УПЛ\"\n")
}

func printAnalyzeShortUsage(w io.Writer) {
	fmt.Fprintf(w, "Використання: %s analyze --count <5..100> --subject <назва> [--seed <int64>]\n", appName)
}

func printAnalyzeHelp(w io.Writer) {
	fmt.Fprintf(w, "%s analyze — запуск аналізу серії футбольних матчів (варіант 18)\n\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --count int      Кількість матчів від 5 до 100 включно (обов'язковий)")
	fmt.Fprintln(w, "  --subject string Назва турніру або ліги, 1..100 символів після обрізання пробілів (обов'язковий)")
	fmt.Fprintln(w, "  --seed int64     Фіксований seed для відтворюваної генерації (необов'язковий)")
	fmt.Fprintln(w, "  -h, --help       Показати довідку для підкоманди analyze")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Коди завершення:")
	fmt.Fprintln(w, "  0  Успішне виконання")
	fmt.Fprintln(w, "  1  Помилка отримання або аналізу даних")
	fmt.Fprintln(w, "  2  Помилка виклику або аргументів командного рядка")
}

func runInteractive(stdin io.Reader, stdout, stderr io.Writer) int {
	fmt.Fprintln(stdout, "Лабораторна робота №3, варіант 18")
	fmt.Fprintln(stdout, "Результативність футбольних матчів")
	fmt.Fprintf(stdout, "Тип: int; одиниця: голи в матчі; діапазон: %d–%d\n", analyzer.MinMatchGoals, analyzer.MaxMatchGoals)
	fmt.Fprintln(stdout, "Категорії: 0 – без голів, 1–2 – низька, 3–4 – середня, 5+ – висока")

	scanner := bufio.NewScanner(stdin)
	var count int
	for {
		fmt.Fprintf(stdout, "Введіть кількість матчів (%d–%d): ", analyzer.MinMatchCount, analyzer.MaxMatchCount)
		if !scanner.Scan() {
			return inputFailure(scanner.Err(), stderr)
		}
		value, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err == nil && analyzer.ValidateCount(value) == nil {
			count = value
			break
		}
		fmt.Fprintf(stderr, "Введіть ціле число від %d до %d.\n", analyzer.MinMatchCount, analyzer.MaxMatchCount)
	}

	for {
		fmt.Fprint(stdout, "Введіть турнір або лігу: ")
		if !scanner.Scan() {
			return inputFailure(scanner.Err(), stderr)
		}
		competition, err := analyzer.ValidateCompetition(scanner.Text())
		if err != nil {
			fmt.Fprintln(stderr, err)
			continue
		}
		return analyze(count, competition, nil, stdout, stderr, cli.WriteInteractiveReport)
	}
}

func inputFailure(err error, stderr io.Writer) int {
	if err != nil {
		fmt.Fprintf(stderr, "Помилка читання: %v\n", err)
		return exitDataErr
	}
	fmt.Fprintln(stderr, "Введення завершено до отримання всіх даних.")
	return exitUsageErr
}

type footballGoalsSource struct{}

func (footballGoalsSource) Generate(count int, competition string) ([]int, error) {
	return footballgoals.Generate(count, competition)
}

func (footballGoalsSource) GenerateWithSeed(count int, competition string, seed int64) ([]int, error) {
	return footballgoals.GenerateWithSeed(count, competition, seed)
}

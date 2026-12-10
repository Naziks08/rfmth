package main

import (
	"errors"
	"flag"
	"fmt"
	"github.com/Naziks08/rfmth/analyzer"
	"github.com/Naziks08/rfmth/presentation"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/footballgoals"
	"io"
	"os"
)

const (
	appName    = "rfmth"
	appVersion = "1.0.0"

	exitSuccess  = 0
	exitDataErr  = 1
	exitUsageErr = 2
)

// GoalSource описує джерело даних про результативність футбольних матчів.
type GoalSource interface {
	Generate(count int, competition string) ([]int, error)
	GenerateWithSeed(count int, competition string, seed int64) ([]int, error)
}

type footballGoalsSource struct{}

func (footballGoalsSource) Generate(count int, competition string) ([]int, error) {
	return footballgoals.Generate(count, competition)
}

func (footballGoalsSource) GenerateWithSeed(count int, competition string, seed int64) ([]int, error) {
	return footballgoals.GenerateWithSeed(count, competition, seed)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, footballGoalsSource{}))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, source GoalSource) int {
	if len(args) == 0 {
		return runInteractive(stdin, stdout, stderr, source)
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
		return runAnalyze(rest, stdout, stderr, source, presentation.WriteReport)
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

func runAnalyze(args []string, stdout, stderr io.Writer, source GoalSource, writeReport func(io.Writer, analyzer.MatchReport) error) int {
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

	if source == nil {
		fmt.Fprintln(stderr, "Помилка генератора: джерело даних не налаштовано.")
		return exitDataErr
	}

	var rawGoals []int
	if hasSeed {
		rawGoals, err = source.GenerateWithSeed(count, cleanSubject, seed)
	} else {
		rawGoals, err = source.Generate(count, cleanSubject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генератора: %v\n", err)
		return exitDataErr
	}

	if err := analyzer.ValidateRawGoals(rawGoals, count); err != nil {
		fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
		return exitDataErr
	}

	series, err := analyzer.NewMatchSeries(cleanSubject, rawGoals)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
		return exitDataErr
	}

	report, err := series.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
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

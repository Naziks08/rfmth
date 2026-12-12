package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Naziks08/rfmth/analyzer"
	"github.com/Naziks08/rfmth/analyzer/cli"
	"github.com/Naziks08/rfmth/presentation"
)

func runInteractive(stdin io.Reader, stdout, stderr io.Writer, source cli.GoalSource) int {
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
		return runAnalyze([]string{"--count", strconv.Itoa(count), "--subject", competition}, stdout, stderr, source, presentation.WriteInteractiveReport)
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

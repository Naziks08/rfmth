// Package presentation відповідає за форматування результатів аналізу
// у переданий io.Writer без виконання предметних обчислень.
package presentation

import (
	"fmt"
	"io"
	"strings"

	"github.com/Naziks08/rfmth/analyzer"
)

// WriteReport виводить структурований звіт аналізу футбольних матчів у w.
func WriteReport(w io.Writer, report analyzer.MatchReport) error {
	return writeReport(w, report, false)
}

// WriteInteractiveReport друкує компактний результат після запитів у терміналі.
func WriteInteractiveReport(w io.Writer, report analyzer.MatchReport) error {
	return writeReport(w, report, true)
}

func writeReport(w io.Writer, report analyzer.MatchReport, interactive bool) error {
	if w == nil {
		return fmt.Errorf("потік виведення не може бути nil")
	}

	var b strings.Builder
	gap, indent := "\n", "  "
	if interactive {
		gap, indent = "", " "
		b.WriteByte('\n')
	} else {
		b.WriteString("Результативність футбольних матчів (варіант 18)\n")
	}
	fmt.Fprintf(&b, "Турнір або ліга: %s\nОтриманий ряд: %v голів\n", report.Competition, report.Goals)
	stats := report.Stats
	if interactive {
		fmt.Fprintf(&b, "Кількість: %d\nСума: %d\nМінімум: %d\nМаксимум: %d\nСереднє: %.2f\n",
			stats.Count, stats.Sum, stats.Min, stats.Max, stats.Average)
	} else {
		fmt.Fprintf(&b, "\nСтатистика:\n  Кількість матчів: %d\n  Сума голів:       %d\n  Мінімум:          %d\n  Максимум:         %d\n  Середнє:          %.2f\n",
			stats.Count, stats.Sum, stats.Min, stats.Max, stats.Average)
	}

	fmt.Fprintln(&b, gap+"Категорії у визначеному порядку:")
	for _, item := range report.Categories {
		fmt.Fprintf(&b, "%s%-25s %d\n", indent, item.Category, item.Count)
	}

	if !interactive || len(report.Duplicates) > 0 {
		fmt.Fprintln(&b, gap+"Повторювані значення:")
	}
	if len(report.Duplicates) == 0 {
		fmt.Fprintln(&b, indent+"Повторів немає.")
	} else {
		for _, dup := range report.Duplicates {
			fmt.Fprintf(&b, "%s%d голів - %d раз(и)\n", indent, dup.Goals, dup.Count)
		}
	}

	_, err := io.WriteString(w, b.String())
	return err
}

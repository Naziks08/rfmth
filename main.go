package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/footballgoals"
)

const (
	minCount = 5
	maxCount = 100
	minGoals = 0
	maxGoals = 12
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Лабораторна робота №2, варіант 18")
	fmt.Println("Результативність футбольних матчів")
	fmt.Println("Тип: int; одиниця: голи в матчі; діапазон: 0–12")
	fmt.Println("Категорії: 0 – без голів, 1–2 – низька, 3–4 – середня, 5+ – висока")

	count := readCount(reader)
	competition := readCompetition(reader)
	values, err := footballgoals.Generate(count, competition)
	if err != nil {
		fmt.Printf("Помилка генератора: %v\n", err)
		return
	}
	if len(values) != count {
		fmt.Printf("Помилка: очікувалося %d значень, отримано %d\n", count, len(values))
		return
	}
	for _, value := range values {
		if value < minGoals || value > maxGoals {
			fmt.Printf("Помилка: значення %d поза діапазоном %d–%d\n", value, minGoals, maxGoals)
			return
		}
	}

	fmt.Printf("\nТурнір або ліга: %s\n", competition)
	fmt.Printf("Отриманий ряд: %v голів\n", values)
	printStatistics(values)

	frequencies := frequenciesOf(values)
	fmt.Println("Категорії у визначеному порядку:")
	for _, category := range []string{"без голів", "низька результативність", "середня", "висока"} {
		fmt.Printf(" %-25s %d\n", category, categoryFrequency(values, category))
	}
	printDuplicates(values, frequencies)

	seed := int64(18)
	first, firstErr := footballgoals.GenerateWithSeed(5, competition, seed)
	second, secondErr := footballgoals.GenerateWithSeed(5, competition, seed)
	if firstErr == nil && secondErr == nil {
		fmt.Printf("\nПеревірка seed %d: однаковий результат - %v\n", seed, equalSlices(first, second))
		fmt.Printf("Контрольний малий ряд: %v\n", first)
	}
}

func readCount(reader *bufio.Reader) int {
	for {
		fmt.Printf("Введіть кількість матчів (%d–%d): ", minCount, maxCount)
		line, _ := reader.ReadString('\n')
		value, err := strconv.Atoi(strings.TrimSpace(line))
		if err == nil && value >= minCount && value <= maxCount {
			return value
		}
		fmt.Println("Помилка: введіть ціле число від 5 до 100.")
	}
}

func readCompetition(reader *bufio.Reader) string {
	for {
		fmt.Print("Введіть турнір або лігу: ")
		line, _ := reader.ReadString('\n')
		value := strings.TrimSpace(line)
		if value != "" {
			return value
		}
		fmt.Println("Помилка: предметний параметр не може бути порожнім.")
	}
}

func printStatistics(values []int) {
	min, max := values[0], values[0]
	sum := 0
	for _, value := range values {
		sum += value
		if value < min {
			min = value
		}
		if value > max {
			max = value
		}
	}
	fmt.Printf("Кількість: %d\nСума: %d\nМінімум: %d\nМаксимум: %d\nСереднє: %.2f\n", len(values), sum, min, max, float64(sum)/float64(len(values)))
}

func categoryFrequency(values []int, category string) int {
	count := 0
	for _, value := range values {
		if categoryOf(value) == category {
			count++
		}
	}
	return count
}

func categoryOf(value int) string {
	switch {
	case value == 0:
		return "без голів"
	case value <= 2:
		return "низька результативність"
	case value <= 4:
		return "середня"
	default:
		return "висока"
	}
}

func frequenciesOf(values []int) map[int]int {
	frequencies := make(map[int]int)
	for _, value := range values {
		frequencies[value]++
	}
	return frequencies
}

func printDuplicates(values []int, frequencies map[int]int) {
	duplicates := make([]int, 0)
	for value, frequency := range frequencies {
		if frequency > 1 {
			duplicates = append(duplicates, value)
		}
	}
	sort.Ints(duplicates)
	if len(duplicates) == 0 {
		fmt.Println("Повторів немає.")
		return
	}
	fmt.Println("Повторювані значення:")
	for _, value := range duplicates {
		fmt.Printf(" %d голів - %d раз(и)\n", value, frequencies[value])
	}
	for _, value := range duplicates {
		manualCount := 0
		for _, item := range values {
			if item == value {
				manualCount++
			}
		}
		if manualCount != frequencies[value] {
			fmt.Println("Помилка: частоти map і повного перебору не збігаються.")
		}
	}
}

func equalSlices(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}


package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/Naziks08/rfmth/analyzer"
)

const (
	appName    = "rfmth"
	appVersion = "1.2.0"

	exitSuccess  = 0
	exitDataErr  = 1
	exitUsageErr = 2
)

// Run обробляє аргументи командного рядка та повертає код завершення.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, source GoalSource) int {
	if len(args) == 0 {
		return runInteractive(stdin, stdout, stderr, source)
	}
	if args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка виклику: не вказано підкоманду (очікується live, new, analyze, help або version).")
		printShortUsage(stderr)
		return exitUsageErr
	}

	subcommand := args[0]
	rest := args[1:]

	switch subcommand {
	case "analyze", "new", "live":
		return runAnalyze(subcommand, rest, stdout, stderr, source, WriteReport)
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

func runAnalyze(command string, args []string, stdout, stderr io.Writer, source GoalSource, writeReport func(io.Writer, analyzer.MatchReport) error) int {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var opts analyzeOptions
	opts.flags(fs)

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			if fs.NArg() > 0 {
				fmt.Fprintf(stderr, "Помилка параметрів: зайві аргументи після прапорця довідки: %v\n", fs.Args())
				return exitUsageErr
			}
			if command == "new" || command == "live" {
				printGeneratorHelp(stdout, command)
			} else {
				printAnalyzeHelp(stdout)
			}
			return exitSuccess
		}
		fmt.Fprintf(stderr, "Помилка параметрів %s: %v\n", command, err)
		printAnalyzeShortUsage(stderr, command)
		return exitUsageErr
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка параметрів: зайві позиційні аргументи: %v\n", fs.Args())
		printAnalyzeShortUsage(stderr, command)
		return exitUsageErr
	}

	if err := opts.validate(fs); err != nil {
		fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
		return exitUsageErr
	}
	if command == "live" {
		return runLive(opts, source, stdout, stderr)
	}

	data, err := opts.collect(source)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitDataErr
	}
	report, err := data.Series.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return exitDataErr
	}
	if command == "new" {
		base := data.AcquiredAt.Format("matches-20060102-150405.000000000")
		opts.save, opts.report = base+".json", base+".html"
	}
	if err := opts.writeFiles(data, report); err != nil {
		fmt.Fprintln(stderr, err)
		return exitDataErr
	}

	if err := writeReport(stdout, report); err != nil {
		fmt.Fprintf(stderr, "Помилка виведення: %v\n", err)
		return exitDataErr
	}
	if command == "new" {
		fmt.Fprintf(stdout, "\nФайл даних: %s\nHTML-звіт: %s\n", opts.save, opts.report)
		openInBrowser(opts.report, stdout, stderr)
	}
	return exitSuccess
}

func printShortUsage(w io.Writer) {
	fmt.Fprintf(w, "Використання: %s [live|new|analyze|help|version] [прапорці]\n", appName)
	fmt.Fprintf(w, "Запустіть '%s help' або '%s analyze -h' для довідки.\n", appName, appName)
}

func printRootHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — CLI-аналізатор результативності футбольних матчів\n", appName)
	fmt.Fprintln(w, "Наскрізний варіант: № 18 — Результативність футбольних матчів")
	fmt.Fprintln(w, "Тип даних: int; одиниця: голи в матчі; діапазон: 0–12")
	fmt.Fprintln(w, "Категорії: 0 – без голів, 1–2 – низька результативність, 3–4 – середня, 5+ – висока")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  live      Генерувати нові матчі при кожному оновленні сторінки в браузері")
	fmt.Fprintln(w, "  new       Згенерувати нові матчі й зберегти їх у JSON та HTML з новими іменами")
	fmt.Fprintln(w, "  analyze   Проаналізувати матчі з генератора (online) або JSON (offline)")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію утиліти та варіант")
	fmt.Fprintln(w, "Типовий режим — online. У режимі offline без --input читається dataset.json.")
	fmt.Fprintln(w, "Для --save та --report виберіть вільні імена. Наявні файли не перезаписуються.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Приклади:")
	fmt.Fprintln(w, "  go run . -- live")
	fmt.Fprintln(w, "  go run . -- new")
	fmt.Fprintln(w, "  go run . -- analyze --mode offline --input dataset.json --report matches.html")
	fmt.Fprintln(w, "  go run .    (введіть кількість матчів і назву ліги в терміналі)")
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"УПЛ\"\n", appName)
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"УПЛ\" --seed 42\n", appName)
	fmt.Fprintf(w, "  go run . -- analyze --count 20 --subject \"УПЛ\"\n")
}

func printGeneratorHelp(w io.Writer, command string) {
	fmt.Fprintln(w, "Нові результати футбольних матчів (варіант 18)")
	printAnalyzeShortUsage(w, command)
	fmt.Fprintln(w, "Типово програма генерує 12 матчів для турніру «Кубок України».")
	if command == "live" {
		fmt.Fprintln(w, "Відкрийте локальну адресу в браузері. Натискайте F5 для нових матчів.")
		fmt.Fprintln(w, "Файли не створюються. Для зупинки натисніть Ctrl+C у терміналі.")
		return
	}
	fmt.Fprintln(w, "Кожен запуск зберігає JSON та HTML з часом генерації в назвах файлів.")
	fmt.Fprintln(w, "У терміналі Windows програма також відкриває новий HTML у браузері.")
}

func printAnalyzeShortUsage(w io.Writer, command string) {
	if command == "new" || command == "live" {
		fmt.Fprintf(w, "Використання: %s %s [--count <5..100>] [--subject <назва>]\n", appName, command)
		return
	}
	fmt.Fprintf(w, "Використання: %s analyze [--mode online] --count <5..100> --subject <назва> [--seed N] [--save PATH] [--report PATH]\nабо: analyze --mode offline [--input PATH] [--report PATH]\n", appName)
}

func printAnalyzeHelp(w io.Writer) {
	fmt.Fprintf(w, "%s analyze — запуск аналізу серії футбольних матчів (варіант 18)\n\n", appName)
	fmt.Fprintln(w, "Режим online (типово): --count та --subject обов’язкові. --input заборонено.")
	fmt.Fprintln(w, "Режим offline: --input PATH (типово dataset.json). --count, --subject, --seed і --save заборонені.")
	fmt.Fprintln(w, "  --mode online|offline    Джерело матчів")
	fmt.Fprintln(w, "  --save PATH              Зберегти новий JSON у режимі online")
	fmt.Fprintln(w, "  --report PATH            Створити HTML в обох режимах")
	fmt.Fprintln(w, "Шляхи відносні до поточного каталогу. Наявні файли не перезаписуються.")
	fmt.Fprintln(w, "Прапорці генератора (online):")
	fmt.Fprintln(w, "  --count int      Кількість матчів від 5 до 100 включно (обов'язковий)")
	fmt.Fprintln(w, "  --subject string Назва турніру або ліги, 1..100 символів після обрізання пробілів (обов'язковий)")
	fmt.Fprintln(w, "  --seed int64     Фіксований seed для відтворюваної генерації (необов'язковий)")
	fmt.Fprintln(w, "  -h, --help       Показати довідку для підкоманди analyze")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Коди завершення:")
	fmt.Fprintln(w, "  0  Успішне виконання")
	fmt.Fprintln(w, "  1  Помилка даних, файлів, шаблону або аналізу")
	fmt.Fprintln(w, "  2  Помилка виклику або аргументів командного рядка")
}

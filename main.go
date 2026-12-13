package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/artemchava5-del/f1-laps-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
)

const (
	appName    = "f1-laps-analyzer"
	appVersion = "0.3.0"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run обирає підкоманду CLI та повертає код завершення (0, 1 або 2).
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: не вказано підкоманду. Використайте 'help' для перегляду довідки.")
		printUsage(stderr)
		return 2
	}

	switch args[0] {
	case "help", "-h", "--help":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда 'help' не приймає додаткових аргументів.")
			return 2
		}
		printUsage(stdout)
		return 0

	case "version":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда 'version' не приймає додаткових аргументів.")
			return 2
		}
		fmt.Fprintf(stdout, "%s версія %s (Варіант 17: Час кола у Формулі-1)\n", appName, appVersion)
		return 0

	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)

	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		printUsage(stderr)
		return 2
	}
}

// runAnalyze розбирає прапорці, валідує вхідні дані, викликає генератор і друкує звіт.
func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		printAnalyzeUsage(stderr)
	}

	count := fs.Int("count", 0, "кількість кіл для аналізу (обов'язково, від 5 до 100)")
	subject := fs.String("subject", "", "ім'я або ідентифікатор пілота (обов'язково, 1..100 символів)")
	seed := fs.Int64("seed", 0, "початкове значення генератора для відтворюваності (необов'язково)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: несподівані зайві аргументи: %v\n", fs.Args())
		return 2
	}

	// Фіксуємо, які саме прапорці були передані користувачем (зокрема --seed 0).
	provided := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})

	if !provided["count"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не вказано.")
		return 2
	}
	if *count < analyzer.MinCount || *count > analyzer.MaxCount {
		fmt.Fprintf(stderr, "Помилка: --count має бути в межах від %d до %d, отримано %d.\n",
			analyzer.MinCount, analyzer.MaxCount, *count)
		return 2
	}

	if !provided["subject"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не вказано.")
		return 2
	}
	cleanSubject := strings.TrimSpace(*subject)
	if cleanSubject == "" {
		fmt.Fprintln(stderr, "Помилка: значення --subject не може бути порожнім.")
		return 2
	}
	if len([]rune(cleanSubject)) > analyzer.MaxDriverLen {
		fmt.Fprintf(stderr, "Помилка: довжина --subject перевищує %d символів.\n", analyzer.MaxDriverLen)
		return 2
	}

	// Викликаємо звичайний генератор або генератор із фіксованим seed.
	var (
		values []int
		err    error
	)
	if provided["seed"] {
		values, err = f1laps.GenerateWithSeed(*count, cleanSubject, *seed)
	} else {
		values, err = f1laps.Generate(*count, cleanSubject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", err)
		return 1
	}

	series, err := analyzer.NewLapSeries(cleanSubject, values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка валідації даних: %v\n", err)
		return 1
	}

	report := series.Analyze()
	printReport(stdout, series, report, provided["seed"], *seed)
	return 0
}

func printReport(w io.Writer, series analyzer.LapSeries, report analyzer.LapReport, hasSeed bool, seed int64) {
	fmt.Fprintln(w, "=== Варіант 17. Час кола у Формулі-1 ===")
	fmt.Fprintf(w, "Пілот: %s\n", report.Driver)
	if hasSeed {
		fmt.Fprintf(w, "Режим генерації: фіксований seed (%d)\n", seed)
	} else {
		fmt.Fprintln(w, "Режим генерації: стандартний")
	}
	fmt.Fprintf(w, "Отриманий зріз (%d значень, мс): %v\n", report.Count, series.Laps())

	fmt.Fprintln(w, "\n--- Статистика ---")
	fmt.Fprintf(w, "Кількість кіл: %d\n", report.Count)
	fmt.Fprintf(w, "Сумарний час: %d мс\n", report.Sum)
	fmt.Fprintf(w, "Найшвидше коло (мінімум): %d мс\n", report.Min)
	fmt.Fprintf(w, "Найповільніше коло (максимум): %d мс\n", report.Max)
	fmt.Fprintf(w, "Середній час кола: %.2f мс\n", report.Average)

	fmt.Fprintln(w, "\n--- Розподіл за категоріями ---")
	for _, item := range report.Categories {
		fmt.Fprintf(w, "%-14s : %d\n", item.Category, item.Count)
	}

	fmt.Fprintln(w, "\n--- Повторювані значення ---")
	if len(report.Duplicates) == 0 {
		fmt.Fprintln(w, "Повторюваних значень не знайдено.")
	} else {
		for _, dup := range report.Duplicates {
			fmt.Fprintf(w, "%d мс - %d раз(ів)\n", dup.LapTime, dup.Count)
		}
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, "Використання: %s <підкоманда> [прапорці]\n\n", appName)
	fmt.Fprintln(w, "Варіант 17: Час кола у Формулі-1 (діапазон 60000-180000 мс)")
	fmt.Fprintln(w, "\nДоступні підкоманди:")
	fmt.Fprintln(w, "  analyze   Згенерувати та проаналізувати час кіл пілота")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
	fmt.Fprintln(w, "\nПриклад:")
	fmt.Fprintf(w, "  %s analyze --count 20 --subject \"Lewis Hamilton\" --seed 42\n", appName)
}

func printAnalyzeUsage(w io.Writer) {
	fmt.Fprintf(w, "Використання: %s analyze --count <N> --subject <пілот> [--seed <S>]\n\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --count int       Кількість кіл для аналізу (обов'язково, 5..100)")
	fmt.Fprintln(w, "  --subject string  Ім'я або код пілота (обов'язково, 1..100 символів)")
	fmt.Fprintln(w, "  --seed int        Зерно генератора для відтворюваного запуску (необов'язково)")
}
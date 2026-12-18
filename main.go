package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/artemchava5-del/f1-laps-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
)

const (
	appName         = "f1-laps-analyzer"
	appVersion      = "0.4.0"
	defaultDataset  = "dataset.json"
	defaultTemplate = "report.tmpl.html"
)

// Вбудовуємо шаблон у виконуваний файл як запасний варіант, якщо окремий файл відсутній.
//
//go:embed report.tmpl.html
var embeddedReportTemplate string

// lapSourceFunc дозволяє підміняти генератор даних у тестах (наприклад, для перевірки лічильника викликів).
type lapSourceFunc func(count int, subject string, hasSeed bool, seed int64) ([]int, error)

// appDeps групує залежності CLI (генератор та годинник) для відтворюваних тестів.
type appDeps struct {
	source lapSourceFunc
	now    func() time.Time
}

func defaultDeps() appDeps {
	return appDeps{
		source: func(count int, subject string, hasSeed bool, seed int64) ([]int, error) {
			if hasSeed {
				return f1laps.GenerateWithSeed(count, subject, seed)
			}
			return f1laps.Generate(count, subject)
		},
		now: time.Now,
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return runWithDeps(args, stdout, stderr, defaultDeps())
}

// runWithDeps обирає підкоманду CLI та повертає код завершення (0, 1 або 2).
func runWithDeps(args []string, stdout, stderr io.Writer, deps appDeps) int {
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
		return runAnalyze(args[1:], stdout, stderr, deps)

	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		printUsage(stderr)
		return 2
	}
}

// runAnalyze розбирає прапорці, перевіряє сумісність параметрів і керує режимами online/offline.
func runAnalyze(args []string, stdout, stderr io.Writer, deps appDeps) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		printAnalyzeUsage(stderr)
	}

	mode := fs.String("mode", "online", "режим роботи: online або offline")
	count := fs.Int("count", 0, "кількість кіл (5..100, лише для online)")
	subject := fs.String("subject", "", "ім'я або код пілота (1..100 символів, лише для online)")
	seed := fs.Int64("seed", 0, "зерно генератора для відтворюваності (необов'язково, лише для online)")
	savePath := fs.String("save", "", "шлях нового JSON-файла для збереження набору (лише для online)")
	inputPath := fs.String("input", defaultDataset, "шлях вхідного JSON-файла (типово dataset.json, лише для offline)")
	reportPath := fs.String("report", "", "шлях нового HTML-файла звіту")
	templatePath := fs.String("template", defaultTemplate, "шлях до HTML-шаблону")
	verifyDuplicates := fs.Bool("verify-duplicates", false, "звірити пошук повторів вкладеними циклами з map")
	duplicatesOutput := fs.String("duplicates-output", "", "шлях нового JSON-файла для збереження результату звірки повторів")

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

	// Запам'ятовуємо, які саме прапорці передав користувач у командному рядку.
	provided := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})

	cleanMode := strings.TrimSpace(*mode)
	if cleanMode != "online" && cleanMode != "offline" {
		fmt.Fprintf(stderr, "Помилка: невідомий режим %q (допустимо: online або offline).\n", *mode)
		return 2
	}

	// Відхиляємо порожні явно передані шляхи.
	if provided["save"] && strings.TrimSpace(*savePath) == "" {
		fmt.Fprintln(stderr, "Помилка: прапорець --save не може мати порожній шлях.")
		return 2
	}
	if provided["input"] && strings.TrimSpace(*inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка: прапорець --input не може мати порожній шлях.")
		return 2
	}
	if provided["report"] && strings.TrimSpace(*reportPath) == "" {
		fmt.Fprintln(stderr, "Помилка: прапорець --report не може мати порожній шлях.")
		return 2
	}
	if provided["template"] && strings.TrimSpace(*templatePath) == "" {
		fmt.Fprintln(stderr, "Помилка: прапорець --template не може мати порожній шлях.")
		return 2
	}

	// Перевіряємо правила сумісності прапорців для режимів online та offline.
	var cleanSubject string
	if cleanMode == "online" {
		if provided["input"] {
			fmt.Fprintln(stderr, "Помилка: прапорець --input заборонений у режимі online.")
			return 2
		}
		if !provided["count"] {
			fmt.Fprintln(stderr, "Помилка: у режимі online обов'язковий прапорець --count.")
			return 2
		}
		if *count < analyzer.MinCount || *count > analyzer.MaxCount {
			fmt.Fprintf(stderr, "Помилка: --count має бути в межах від %d до %d, отримано %d.\n",
				analyzer.MinCount, analyzer.MaxCount, *count)
			return 2
		}
		if !provided["subject"] {
			fmt.Fprintln(stderr, "Помилка: у режимі online обов'язковий прапорець --subject.")
			return 2
		}
		cleanSubject = strings.TrimSpace(*subject)
		if cleanSubject == "" {
			fmt.Fprintln(stderr, "Помилка: значення --subject не може бути порожнім.")
			return 2
		}
		if len([]rune(cleanSubject)) > analyzer.MaxDriverLen {
			fmt.Fprintf(stderr, "Помилка: довжина --subject перевищує %d символів.\n", analyzer.MaxDriverLen)
			return 2
		}
	} else {
		for _, forbidden := range []string{"count", "subject", "seed", "save"} {
			if provided[forbidden] {
				fmt.Fprintf(stderr, "Помилка: прапорець --%s заборонений у режимі offline.\n", forbidden)
				return 2
			}
		}
	}

	// Забороняємо однаковий шлях для вхідних, вихідних файлів і шаблону до запису.
	if provided["save"] && provided["report"] && sameFilePath(*savePath, *reportPath) {
		fmt.Fprintln(stderr, "Помилка: шляхи --save та --report не можуть збігатися.")
		return 2
	}
	if cleanMode == "offline" && provided["report"] && sameFilePath(*inputPath, *reportPath) {
		fmt.Fprintln(stderr, "Помилка: вихідний шлях --report не може збігатися із вхідним --input.")
		return 2
	}
	if provided["save"] && provided["template"] && sameFilePath(*savePath, *templatePath) {
		fmt.Fprintln(stderr, "Помилка: шлях --save не може збігатися із шаблоном --template.")
		return 2
	}
	if provided["report"] && provided["template"] && sameFilePath(*reportPath, *templatePath) {
		fmt.Fprintln(stderr, "Помилка: шлях --report не може збігатися із шаблоном --template.")
		return 2
	}

	// Отримуємо набір даних: з генератора (online) або з JSON-файла (offline).
	var (
		series     analyzer.LapSeries
		dataSource string
		observedAt time.Time
		seedPtr    *int64
	)

	if cleanMode == "online" {
		values, err := deps.source(*count, cleanSubject, provided["seed"], *seed)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", err)
			return 1
		}
		series, err = analyzer.NewLapSeries(cleanSubject, values)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка валідації даних: %v\n", err)
			return 1
		}
		dataSource = analyzer.SourceGenerator
		observedAt = deps.now().UTC()
		if provided["seed"] {
			s := *seed
			seedPtr = &s
		}
	} else {
		ds, loadedSeries, loadedTime, err := analyzer.LoadDatasetFromFile(*inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка завантаження JSON: %v\n", err)
			return 1
		}
		series = loadedSeries
		dataSource = ds.Source
		observedAt = loadedTime
		seedPtr = ds.Seed
	}

	// Спільний аналіз для обох режимів.
report := series.Analyze()
	var dupJSONBytes []byte
	if *verifyDuplicates {
		nestedDuplicates := analyzer.FindDuplicatesNested(series.Laps())
		isMatch := analyzer.VerifyDuplicates(nestedDuplicates, report.Duplicates)
		if !isMatch {
			fmt.Fprintln(stderr, "Помилка звірки повторів: результати вкладених циклів та map не збігаються.")
			return 1
		}
		if provided["duplicates-output"] {
			var err error
			dupJSONBytes, err = analyzer.MarshalVerificationReport(isMatch, nestedDuplicates)
			if err != nil {
				fmt.Fprintf(stderr, "Помилка підготовки JSON звірки повторів: %v\n", err)
				return 1
			}
		}
	}
	// Повністю готуємо JSON та HTML у пам'яті перед створенням файлів на диску.
	var (
		jsonBytes []byte
		htmlBytes []byte
		err       error
	)

	if provided["save"] {
		ds := analyzer.NewDatasetFile(series, observedAt, seedPtr)
		jsonBytes, err = analyzer.MarshalDataset(ds)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
			return 1
		}
	}

	if provided["report"] {
		tmplText, err := loadTemplateSource(*templatePath, provided["template"])
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання шаблону: %v\n", err)
			return 1
		}
		view := analyzer.BuildHTMLReportView(series, report, dataSource, cleanMode, seedPtr, observedAt, deps.now())
		htmlBytes, err = analyzer.RenderHTMLReport(tmplText, view)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка формування HTML-звіту: %v\n", err)
			return 1
		}
	}
	if provided["duplicates-output"] {
		if err := analyzer.WriteNewFile(*duplicatesOutput, dupJSONBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження JSON звірки повторів: %v\n", err)
			return 1
		}
	}
	// Записуємо файли із забороною перезапису (JSON першим, HTML другим).
	jsonSaved := false
	if provided["save"] {
		if err := analyzer.WriteNewFile(*savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження JSON: %v\n", err)
			return 1
		}
		jsonSaved = true
	}

	if provided["report"] {
		if err := analyzer.WriteNewFile(*reportPath, htmlBytes); err != nil {
			if jsonSaved {
				fmt.Fprintf(stderr, "Помилка збереження HTML (%v). Увага: JSON-набір уже успішно створено за шляхом %q.\n",
					err, *savePath)
			} else {
				fmt.Fprintf(stderr, "Помилка збереження HTML: %v\n", err)
			}
			return 1
		}
	}
	if provided["duplicates-output"] {
		if err := analyzer.WriteNewFile(*duplicatesOutput, dupJSONBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження JSON звірки повторів: %v\n", err)
			return 1
		}
	}
	if provided["duplicates-output"] {
		fmt.Fprintf(stdout, "JSON-звіт звірки повторів створено: %s\n", *duplicatesOutput)
	}
	// Виводимо підсумок у stdout.
	printReport(stdout, series, report, cleanMode, dataSource, observedAt, seedPtr)
	if jsonSaved {
		fmt.Fprintf(stdout, "\nJSON-набір збережено: %s\n", *savePath)
	}
	if provided["report"] {
		fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", *reportPath)
	}
if provided["report"] {
		fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", *reportPath)
	}
	if provided["duplicates-output"] {
		fmt.Fprintf(stdout, "JSON-звіт звірки повторів створено: %s\n", *duplicatesOutput)
	}

	return 0
}

// loadTemplateSource читає окремий файл шаблону або повертає вбудований шаблон за замовчуванням.
func loadTemplateSource(path string, explicitlyProvided bool) (string, error) {
	raw, err := os.ReadFile(path)
	if err == nil {
		return string(raw), nil
	}
	if !explicitlyProvided && errors.Is(err, os.ErrNotExist) && embeddedReportTemplate != "" {
		return embeddedReportTemplate, nil
	}
	return "", fmt.Errorf("файл шаблону %q: %w", path, err)
}

func sameFilePath(a, b string) bool {
	absA, errA := filepath.Abs(filepath.Clean(a))
	absB, errB := filepath.Abs(filepath.Clean(b))
	if errA == nil && errB == nil {
		return strings.EqualFold(absA, absB)
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func printReport(
	w io.Writer,
	series analyzer.LapSeries,
	report analyzer.LapReport,
	runMode string,
	dataSource string,
	observedAt time.Time,
	seed *int64,
) {
	fmt.Fprintln(w, "=== Варіант 17. Час кола у Формулі-1 ===")
	fmt.Fprintf(w, "Пілот: %s\n", report.Driver)
	fmt.Fprintf(w, "Режим запуску: %s (походження даних: %s)\n", runMode, dataSource)
	fmt.Fprintf(w, "Час отримання даних: %s\n", observedAt.Format(time.RFC3339))
	if seed != nil {
		fmt.Fprintf(w, "Seed генератора: %d\n", *seed)
	} else {
		fmt.Fprintln(w, "Seed генератора: не використовувався")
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
	fmt.Fprintln(w, "  analyze   Отримати або завантажити дані, проаналізувати та сформувати звіт")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
	fmt.Fprintln(w, "\nПриклади:")
	fmt.Fprintf(w, "  %s analyze --mode online --count 20 --subject \"Lewis Hamilton\" --seed 42 --save dataset.json\n", appName)
	fmt.Fprintf(w, "  %s analyze --mode offline --input dataset.json --report report.html\n", appName)
}

func printAnalyzeUsage(w io.Writer) {
	fmt.Fprintf(w, "Використання:\n")
	fmt.Fprintf(w, "  %s analyze [--mode online] --count <N> --subject <пілот> [--seed <S>] [--save <JSON>] [--report <HTML>]\n", appName)
	fmt.Fprintf(w, "  %s analyze --mode offline [--input <JSON>] [--report <HTML>]\n\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --mode string      Режим роботи: online (типово) або offline")
	fmt.Fprintln(w, "  --count int        Кількість кіл (5..100, обов'язково в online, заборонено в offline)")
	fmt.Fprintln(w, "  --subject string   Ім'я/код пілота (1..100 символів, обов'язково в online, заборонено в offline)")
	fmt.Fprintln(w, "  --seed int         Зерно генератора (необов'язково в online, заборонено в offline)")
	fmt.Fprintln(w, "  --save string      Новий JSON-файл для збереження набору (перезапис заборонено)")
	fmt.Fprintln(w, "  --input string     Вхідний JSON-файл для offline (типово dataset.json)")
	fmt.Fprintln(w, "  --report string    Новий HTML-файл звіту (перезапис заборонено)")
	fmt.Fprintln(w, "  --template string  Шлях до HTML-шаблону (типово report.tmpl.html)")
}

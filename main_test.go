package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLI_OnlineOfflineAndNoGeneratorCall(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "dataset.json")
	htmlPath := filepath.Join(dir, "report.html")

	generatorCalls := 0
	fixedNow := time.Date(2026, 9, 21, 15, 0, 0, 0, time.UTC)
	deps := appDeps{
		source: func(count int, subject string, hasSeed bool, seed int64) ([]int, error) {
			generatorCalls++
			return []int{75000, 85000, 75000, 110000, 140000}, nil
		},
		now: func() time.Time { return fixedNow },
	}

	var stdout, stderr bytes.Buffer

	code := runWithDeps([]string{"analyze", "--count", "5", "--subject", "Lewis Hamilton", "--seed", "42"}, &stdout, &stderr, deps)
	if code != 0 || generatorCalls != 1 {
		t.Fatalf("очікувався код 0 і 1 виклик генератора, отримано code=%d, calls=%d, stderr=%s", code, generatorCalls, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = runWithDeps([]string{"analyze", "--mode", "online", "--count", "5", "--subject", "Lewis Hamilton", "--seed", "42", "--save", jsonPath}, &stdout, &stderr, deps)
	if code != 0 || generatorCalls != 2 {
		t.Fatalf("помилка збереження online: code=%d, calls=%d, stderr=%s", code, generatorCalls, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = runWithDeps([]string{"analyze", "--mode", "offline", "--input", jsonPath, "--report", htmlPath}, &stdout, &stderr, deps)
	if code != 0 {
		t.Fatalf("помилка запуску offline: code=%d, stderr=%s", code, stderr.String())
	}
	if generatorCalls != 2 {
		t.Fatalf("у режимі offline було викликано генератор! calls=%d", generatorCalls)
	}

	stdout.Reset()
	stderr.Reset()
	code = runWithDeps([]string{"analyze", "--mode", "offline", "--input", jsonPath, "--report", htmlPath}, &stdout, &stderr, deps)
	if code != 1 {
		t.Fatalf("очікувався код 1 при спробі перезапису HTML, отримано %d", code)
	}
}

func TestCLI_ValidationAndPartialSave(t *testing.T) {
	deps := defaultDeps()
	var stdout, stderr bytes.Buffer

	invalidArgs := [][]string{
		{"analyze", "--mode", "unknown", "--count", "5", "--subject", "Driver"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Driver", "--input", "a.json"},
		{"analyze", "--mode", "offline", "--count", "5"},
		{"analyze", "--mode", "offline", "--subject", "Driver"},
		{"analyze", "--mode", "offline", "--seed", "42"},
		{"analyze", "--mode", "offline", "--save", "out.json"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Driver", "--save", ""},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Driver", "--save", "same.out", "--report", "same.out"},
	}

	for _, args := range invalidArgs {
		stdout.Reset()
		stderr.Reset()
		if code := runWithDeps(args, &stdout, &stderr, deps); code != 2 {
			t.Errorf("для %v очікувався код 2, отримано %d", args, code)
		}
	}

	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "saved.json")
	badHTMLPath := filepath.Join(dir, "missing-dir", "report.html")

	stdout.Reset()
	stderr.Reset()
	code := runWithDeps([]string{
		"analyze", "--mode", "online", "--count", "5", "--subject", "Max Verstappen", "--seed", "7",
		"--save", jsonPath, "--report", badHTMLPath,
	}, &stdout, &stderr, deps)

	if code != 1 {
		t.Fatalf("очікувався код 1, отримано %d", code)
	}
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatalf("JSON-файл мав бути збережений: %v", err)
	}
	if !strings.Contains(stderr.String(), "JSON-набір уже успішно створено") {
		t.Errorf("у stderr відсутнє повідомлення про вже створений JSON: %s", stderr.String())
	}
}
func TestCLI_DuplicatesVerificationAndFiles(t *testing.T) {
	dir := t.TempDir()
	validInput := filepath.Join(dir, "laps.json")
	invalidInput := filepath.Join(dir, "invalid_laps.json")
	dupOutPath := filepath.Join(dir, "duplicates.json")
	badDupOutPath := filepath.Join(dir, "should_not_exist.json")

	generatorCalls := 0
	fixedNow := time.Date(2026, 9, 21, 15, 0, 0, 0, time.UTC)
	deps := appDeps{
		source: func(count int, subject string, hasSeed bool, seed int64) ([]int, error) {
			generatorCalls++
			return []int{90507, 60000, 90507, 120000, 60000, 180000, 90507}, nil
		},
		now: func() time.Time { return fixedNow },
	}

	var stdout, stderr bytes.Buffer

	// Підготовка валідного контрольного набору через --save (1 виклик генератора)
	code := runWithDeps([]string{
		"analyze", "--mode", "online", "--count", "7", "--subject", "Lewis Hamilton", "--seed", "42",
		"--save", validInput,
	}, &stdout, &stderr, deps)
	if code != 0 || generatorCalls != 1 {
		t.Fatalf("помилка збереження контрольного набору: code=%d, calls=%d, stderr=%s", code, generatorCalls, stderr.String())
	}

	// 1. Перевірка offline з --verify-duplicates --duplicates-output та нуль викликів генератора
	stdout.Reset()
	stderr.Reset()
	code = runWithDeps([]string{
		"analyze", "--mode", "offline", "--input", validInput,
		"--verify-duplicates", "--duplicates-output", dupOutPath,
	}, &stdout, &stderr, deps)
	if code != 0 {
		t.Fatalf("очікувався код 0 у режимі offline, отримано %d, stderr=%s", code, stderr.String())
	}
	if generatorCalls != 1 {
		t.Fatalf("у режимі offline генератор не повинен викликатися! calls=%d", generatorCalls)
	}

	// Запам'ятовуємо вміст створеного файла duplicates.json
	originalContent, err := os.ReadFile(dupOutPath)
	if err != nil {
		t.Fatalf("не вдалося прочитати створений duplicates.json: %v", err)
	}
	if !strings.Contains(string(originalContent), `"match": true`) {
		t.Errorf("у JSON очікувалося \"match\": true, отримано:\n%s", string(originalContent))
	}

	// 2. Перевірка збереження вмісту вже наявного файла результату при повторному запуску
	stdout.Reset()
	stderr.Reset()
	code = runWithDeps([]string{
		"analyze", "--mode", "offline", "--input", validInput,
		"--verify-duplicates", "--duplicates-output", dupOutPath,
	}, &stdout, &stderr, deps)
	if code != 1 {
		t.Fatalf("очікувався код 1 при спробі перезапису існуючого duplicates.json, отримано %d", code)
	}
	afterContent, err := os.ReadFile(dupOutPath)
	if err != nil {
		t.Fatalf("файл duplicates.json зник після невдалого перезапису: %v", err)
	}
	if string(afterContent) != string(originalContent) {
		t.Errorf("вміст існуючого файла результату було змінено!")
	}

	// 3. Перевірка відсутності вихідного файла для некоректного вхідного набору даних
	if err := os.WriteFile(invalidInput, []byte(`{"broken_json":`), 0644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = runWithDeps([]string{
		"analyze", "--mode", "offline", "--input", invalidInput,
		"--verify-duplicates", "--duplicates-output", badDupOutPath,
	}, &stdout, &stderr, deps)
	if code == 0 {
		t.Fatalf("очікувався ненульовий код помилки для некоректного вхідного набору")
	}
	if _, err := os.Stat(badDupOutPath); !os.IsNotExist(err) {
		t.Fatalf("вихідний файл не повинен створюватися при некоректному вхідному наборі даних")
	}
}

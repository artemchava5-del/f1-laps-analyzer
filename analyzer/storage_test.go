package analyzer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDatasetRoundTrip(t *testing.T) {
	observed := time.Date(2026, 9, 21, 14, 30, 0, 0, time.UTC)
	seedVal := int64(0)

	series, err := NewLapSeries("Lewis Hamilton", []int{75000, 85000, 75000, 110000, 140000})
	if err != nil {
		t.Fatalf("помилка створення серії: %v", err)
	}

	ds := NewDatasetFile(series, observed, &seedVal)
	raw, err := MarshalDataset(ds)
	if err != nil {
		t.Fatalf("помилка серіалізації: %v", err)
	}

	path := filepath.Join(t.TempDir(), "dataset.json")
	if err := WriteNewFile(path, raw); err != nil {
		t.Fatalf("помилка запису файла: %v", err)
	}

	loadedDS, loadedSeries, loadedTime, err := LoadDatasetFromFile(path)
	if err != nil {
		t.Fatalf("помилка читання файла: %v", err)
	}

	if loadedDS.SchemaVersion != SchemaVersionV1 || loadedDS.Variant != VariantID {
		t.Errorf("некоректні метадані: %+v", loadedDS)
	}
	if loadedDS.Seed == nil || *loadedDS.Seed != 0 {
		t.Errorf("очікувався seed = 0, отримано %v", loadedDS.Seed)
	}
	if !loadedTime.Equal(observed) {
		t.Errorf("час отримання змінився: очікувалося %v, отримано %v", observed, loadedTime)
	}

	origReport := series.Analyze()
	newReport := loadedSeries.Analyze()
	if origReport.Sum != newReport.Sum || origReport.Min != newReport.Min || origReport.Max != newReport.Max {
		t.Errorf("результати повторного аналізу не збігаються: %+v проти %+v", origReport, newReport)
	}
}

func TestLoadDataset_ValidationErrors(t *testing.T) {
	validSeries, _ := NewLapSeries("Max Verstappen", []int{70000, 80000, 90000, 100000, 110000})
	validRaw, _ := MarshalDataset(NewDatasetFile(validSeries, time.Now().UTC(), nil))
	validJSON := string(validRaw)

	cases := map[string]string{
		"порожній файл":         "",
		"зламаний JSON":         "{",
		"null замість об'єкта":  "null",
		"другий JSON-документ":  validJSON + "\n{}",
		"зайвий текст у кінці":  validJSON + " зайвий текст",
		"невідоме поле":         strings.Replace(validJSON, `"variant": 17,`, `"variant": 17, "extra": 123,`, 1),
		"непідтримувана схема":  strings.Replace(validJSON, SchemaVersionV1, "f1-laps.v99", 1),
		"чужий варіант":         strings.Replace(validJSON, `"variant": 17`, `"variant": 18`, 1),
		"некоректний час":       strings.Replace(validJSON, `"observedAt": "`, `"observedAt": "invalid-`, 1),
		"порожній пілот":        strings.Replace(validJSON, `"Max Verstappen"`, `"   "`, 1),
		"невідповідність count": strings.Replace(validJSON, `"count": 5`, `"count": 6`, 1),
		"менше 5 значень":       strings.Replace(strings.Replace(validJSON, `"count": 5`, `"count": 4`, 1), ",\n    110000", "", 1),
		"значення поза межами":  strings.Replace(validJSON, "70000", "50000", 1),
		"перевищення 1 MiB":     strings.Repeat(" ", MaxInputBytes+10),
	}

	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, _, err := LoadDataset(bytes.NewReader([]byte(payload))); err == nil {
				t.Fatalf("некоректний JSON (%s) було прийнято", name)
			}
		})
	}
}

func TestWriteNewFile_Protection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing.json")

	if err := WriteNewFile(path, []byte("перший запис")); err != nil {
		t.Fatalf("помилка першого запису: %v", err)
	}
	if err := WriteNewFile(path, []byte("перезапис")); err == nil {
		t.Fatal("дозволено перезапис наявного файла")
	}

	content, err := os.ReadFile(path)
	if err != nil || string(content) != "перший запис" {
		t.Fatalf("вміст попереднього файла пошкоджено: %q (%v)", content, err)
	}

	missingDirPath := filepath.Join(dir, "no-such-dir", "out.json")
	if err := WriteNewFile(missingDirPath, []byte("дані")); err == nil {
		t.Fatal("очікувалася помилка при відсутньому батьківському каталозі")
	}
}

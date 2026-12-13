package analyzer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const (
	SchemaVersionV1 = "f1-laps.v1"
	VariantID       = 17
	LapUnitMs       = "мс"
	SourceGenerator = "generator"
	MaxInputBytes   = 1 << 20 // 1 MiB (1 048 576 байтів)
)

// DatasetFile описує суворий JSON-контракт збереженого набору даних (Варіант 17).
type DatasetFile struct {
	SchemaVersion string `json:"schemaVersion"`
	Variant       int    `json:"variant"`
	Subject       string `json:"subject"`
	Unit          string `json:"unit"`
	Source        string `json:"source"`
	ObservedAt    string `json:"observedAt"`
	Seed          *int64 `json:"seed,omitempty"`
	Count         int    `json:"count"`
	Laps          []int  `json:"laps"`
}

// NewDatasetFile формує структуру для серіалізації з перевіреної серії кіл.
func NewDatasetFile(series LapSeries, observedAt time.Time, seed *int64) DatasetFile {
	var seedCopy *int64
	if seed != nil {
		v := *seed
		seedCopy = &v
	}
	laps := series.Laps()
	return DatasetFile{
		SchemaVersion: SchemaVersionV1,
		Variant:       VariantID,
		Subject:       series.Driver(),
		Unit:          LapUnitMs,
		Source:        SourceGenerator,
		ObservedAt:    observedAt.Format(time.RFC3339),
		Seed:          seedCopy,
		Count:         len(laps),
		Laps:          laps,
	}
}

// MarshalDataset серіалізує набір у форматований JSON у пам'яті.
func MarshalDataset(ds DatasetFile) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(ds); err != nil {
		return nil, fmt.Errorf("серіалізація JSON: %w", err)
	}
	return buf.Bytes(), nil
}

// LoadDataset читає та суворо перевіряє один JSON-документ із обмеженням 1 MiB.
func LoadDataset(r io.Reader) (DatasetFile, LapSeries, time.Time, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("читання даних: %w", err)
	}
	if len(raw) > MaxInputBytes {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("розмір файлу перевищує обмеження %d байтів (1 MiB)", MaxInputBytes)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return DatasetFile{}, LapSeries{}, time.Time{}, errors.New("вхідний JSON-файл порожній")
	}

	var ds DatasetFile
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&ds); err != nil {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("декодування JSON: %w", err)
	}

	// Забороняємо другий JSON-документ або сторонній текст після першого об'єкта.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return DatasetFile{}, LapSeries{}, time.Time{}, errors.New("після основного JSON-документа виявлено зайві дані")
	}

	// Перевірка метаданих контракту.
	if ds.SchemaVersion != SchemaVersionV1 {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("непідтримувана версія схеми %q (очікується %q)", ds.SchemaVersion, SchemaVersionV1)
	}
	if ds.Variant != VariantID {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("чужий варіант %d (очікується %d)", ds.Variant, VariantID)
	}
	if strings.TrimSpace(ds.Unit) != LapUnitMs {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("некоректна одиниця вимірювання %q (очікується %q)", ds.Unit, LapUnitMs)
	}
	if strings.TrimSpace(ds.Source) != SourceGenerator {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("невідоме походження даних %q (очікується %q)", ds.Source, SourceGenerator)
	}
	if strings.TrimSpace(ds.ObservedAt) == "" {
		return DatasetFile{}, LapSeries{}, time.Time{}, errors.New("відсутній час отримання набору observedAt")
	}
	observed, err := time.Parse(time.RFC3339, ds.ObservedAt)
	if err != nil {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("час observedAt не відповідає RFC 3339: %w", err)
	}
	if ds.Laps == nil {
		return DatasetFile{}, LapSeries{}, time.Time{}, errors.New("відсутній масив значень laps")
	}
	if ds.Count != len(ds.Laps) {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("поле count (%d) не збігається з довжиною масиву laps (%d)", ds.Count, len(ds.Laps))
	}

	// Повторна предметна валідація через конструктор із ЛР № 3.
	series, err := NewLapSeries(ds.Subject, ds.Laps)
	if err != nil {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("предметна валідація набору: %w", err)
	}

	return ds, series, observed, nil
}

// LoadDatasetFromFile відкриває звичайний файл (не каталог) і завантажує з нього набір.
func LoadDatasetFromFile(path string) (DatasetFile, LapSeries, time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("доступ до файлу %q: %w", path, err)
	}
	if info.IsDir() {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("шлях %q є каталогом, а не файлом", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return DatasetFile{}, LapSeries{}, time.Time{}, fmt.Errorf("відкриття файлу %q: %w", path, err)
	}

	ds, series, observed, loadErr := LoadDataset(f)
	closeErr := f.Close()
	if err := errors.Join(loadErr, closeErr); err != nil {
		return DatasetFile{}, LapSeries{}, time.Time{}, err
	}
	return ds, series, observed, nil
}

// WriteNewFile створює новий файл із забороною перезапису (os.O_EXCL) і прибирає його при збої запису.
func WriteNewFile(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення нового файлу %q: %w", path, err)
	}

	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}

	if err := errors.Join(writeErr, f.Close()); err != nil {
		if rmErr := os.Remove(path); rmErr != nil {
			return fmt.Errorf("запис у %q не вдався (%w), а видалити неповний файл не вдалося: %v", path, err, rmErr)
		}
		return fmt.Errorf("запис у %q (неповний файл видалено): %w", path, err)
	}
	return nil
}
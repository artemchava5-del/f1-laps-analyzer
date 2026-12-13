package analyzer

import (
	"bytes"
	"fmt"
	"html/template"
	"strconv"
	"time"
)

// HTMLCategoryRow описує рядок таблиці категорій для HTML-шаблону.
type HTMLCategoryRow struct {
	Category   LapCategory
	RangeHint  string
	BadgeClass string
	Count      int
}

// HTMLLapRow описує одне коло у таблиці вихідних значень.
type HTMLLapRow struct {
	Number     int
	LapTime    int
	Category   LapCategory
	BadgeClass string
}

// HTMLReportView — модель представлення, яка передається в html/template.
type HTMLReportView struct {
	Variant       int
	VariantTitle  string
	Driver        string
	DataSource    string
	RunMode       string
	SeedLabel     string
	Unit          string
	ObservedAt    string
	GeneratedAt   string
	Count         int
	Sum           int
	Min           int
	Max           int
	Average       float64
	Categories    []HTMLCategoryRow
	HasDuplicates bool
	Duplicates    []DuplicateLap
	Rows          []HTMLLapRow
}

// BuildHTMLReportView готує структуру представлення з результатів аналізу та метаданих.
func BuildHTMLReportView(
	series LapSeries,
	report LapReport,
	dataSource string,
	runMode string,
	seed *int64,
	observedAt time.Time,
	generatedAt time.Time,
) HTMLReportView {
	seedLabel := "не використовувався (випадковий)"
	if seed != nil {
		seedLabel = strconv.FormatInt(*seed, 10)
	}

	categories := make([]HTMLCategoryRow, 0, len(report.Categories))
	for _, item := range report.Categories {
		categories = append(categories, HTMLCategoryRow{
			Category:   item.Category,
			RangeHint:  categoryRangeHint(item.Category),
			BadgeClass: categoryBadgeClass(item.Category),
			Count:      item.Count,
		})
	}

	rawLaps := series.Laps()
	rows := make([]HTMLLapRow, 0, len(rawLaps))
	for i, lap := range rawLaps {
		cat := ClassifyLap(lap)
		rows = append(rows, HTMLLapRow{
			Number:     i + 1,
			LapTime:    lap,
			Category:   cat,
			BadgeClass: categoryBadgeClass(cat),
		})
	}

	return HTMLReportView{
		Variant:       VariantID,
		VariantTitle:  "Час кола у Формулі-1",
		Driver:        report.Driver,
		DataSource:    dataSource,
		RunMode:       runMode,
		SeedLabel:     seedLabel,
		Unit:          LapUnitMs,
		ObservedAt:    observedAt.Format(time.RFC3339),
		GeneratedAt:   generatedAt.UTC().Format(time.RFC3339),
		Count:         report.Count,
		Sum:           report.Sum,
		Min:           report.Min,
		Max:           report.Max,
		Average:       report.Average,
		Categories:    categories,
		HasDuplicates: len(report.Duplicates) > 0,
		Duplicates:    report.Duplicates,
		Rows:          rows,
	}
}

// RenderHTMLReport безпечно підставляє дані в HTML-шаблон через html/template у буфер пам'яті.
func RenderHTMLReport(templateSource string, view HTMLReportView) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(templateSource)
	if err != nil {
		return nil, fmt.Errorf("розбір HTML-шаблону: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, view); err != nil {
		return nil, fmt.Errorf("виконання HTML-шаблону: %w", err)
	}
	return buf.Bytes(), nil
}

func categoryRangeHint(cat LapCategory) string {
	switch cat {
	case CategoryVeryFast:
		return "60000 – 79999 мс"
	case CategoryFast:
		return "80000 – 99999 мс"
	case CategoryMedium:
		return "100000 – 129999 мс"
	default:
		return "130000 – 180000 мс"
	}
}

func categoryBadgeClass(cat LapCategory) string {
	switch cat {
	case CategoryVeryFast:
		return "badge-very-fast"
	case CategoryFast:
		return "badge-fast"
	case CategoryMedium:
		return "badge-medium"
	default:
		return "badge-slow"
	}
}
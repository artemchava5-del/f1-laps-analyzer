package analyzer

import (
	"fmt"
	"strings"
)

// Обмеження варіанта 17 (час кола у мс).
const (
	MinCount     = 5
	MaxCount     = 100
	MinLapTime   = 60000
	MaxLapTime   = 180000
	MaxDriverLen = 100
)

type LapCategory string

const (
	CategoryVeryFast LapCategory = "дуже швидке"
	CategoryFast     LapCategory = "швидке"
	CategoryMedium   LapCategory = "середнє"
	CategorySlow     LapCategory = "повільне"
)

// LapSeries зберігає валідну серію кіл пілота (поля закриті для захисту інваріантів).
type LapSeries struct {
	driver string
	laps   []int
}

type CategoryStat struct {
	Category LapCategory
	Count    int
}

type DuplicateLap struct {
	LapTime int
	Count   int
}

type LapReport struct {
	Driver     string
	Count      int
	Sum        int
	Min        int
	Max        int
	Average    float64
	Categories []CategoryStat
	Duplicates []DuplicateLap
}

// NewLapSeries перевіряє вхідні дані (інваріанти) та створює копію зрізу кіл.
func NewLapSeries(driver string, laps []int) (LapSeries, error) {
	cleanDriver := strings.TrimSpace(driver)
	if cleanDriver == "" {
		return LapSeries{}, fmt.Errorf("параметр пілота не може бути порожнім")
	}
	if len([]rune(cleanDriver)) > MaxDriverLen {
		return LapSeries{}, fmt.Errorf("довжина параметра пілота перевищує %d символів", MaxDriverLen)
	}
	if len(laps) < MinCount || len(laps) > MaxCount {
		return LapSeries{}, fmt.Errorf("кількість значень має бути від %d до %d, отримано %d", MinCount, MaxCount, len(laps))
	}

	copied := make([]int, len(laps))
	for i, v := range laps {
		if v < MinLapTime || v > MaxLapTime {
			return LapSeries{}, fmt.Errorf("значення [%d] = %d мс виходить за межі [%d..%d]", i, v, MinLapTime, MaxLapTime)
		}
		copied[i] = v
	}

	return LapSeries{
		driver: cleanDriver,
		laps:   copied,
	}, nil
}

func (s LapSeries) Driver() string {
	return s.driver
}

// Laps повертає копію зрізу, щоб зовнішній код не міг змінити внутрішній стан.
func (s LapSeries) Laps() []int {
	copied := make([]int, len(s.laps))
	copy(copied, s.laps)
	return copied
}

// ClassifyLap визначає категорію кола за межами варіанта 17.
func ClassifyLap(lapMs int) LapCategory {
	switch {
	case lapMs <= 79999:
		return CategoryVeryFast
	case lapMs <= 99999:
		return CategoryFast
	case lapMs <= 129999:
		return CategoryMedium
	default:
		return CategorySlow
	}
}

// Analyze обчислює базову статистику, розподіл за категоріями та повтори.
func (s LapSeries) Analyze() LapReport {
	sum := 0
	minVal := s.laps[0]
	maxVal := s.laps[0]
	categoryCounts := make(map[LapCategory]int)

	for _, v := range s.laps {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		categoryCounts[ClassifyLap(v)]++
	}

	avg := float64(sum) / float64(len(s.laps))

	// Формуємо категорії у фіксованому порядку умови, а не у випадковому порядку map.
	categoryOrder := []LapCategory{
		CategoryVeryFast,
		CategoryFast,
		CategoryMedium,
		CategorySlow,
	}
	categories := make([]CategoryStat, 0, len(categoryOrder))
	for _, cat := range categoryOrder {
		categories = append(categories, CategoryStat{
			Category: cat,
			Count:    categoryCounts[cat],
		})
	}

	return LapReport{
		Driver:     s.driver,
		Count:      len(s.laps),
		Sum:        sum,
		Min:        minVal,
		Max:        maxVal,
		Average:    avg,
		Categories: categories,
		Duplicates: findDuplicates(s.laps),
	}
}

// findDuplicates знаходить повторювані значення за O(n), зберігаючи порядок їх першої появи.
func findDuplicates(laps []int) []DuplicateLap {
	freq := make(map[int]int)
	for _, v := range laps {
		freq[v]++
	}

	var duplicates []DuplicateLap
	seen := make(map[int]bool)
	for _, v := range laps {
		if freq[v] > 1 && !seen[v] {
			duplicates = append(duplicates, DuplicateLap{
				LapTime: v,
				Count:   freq[v],
			})
			seen[v] = true
		}
	}
	return duplicates
}
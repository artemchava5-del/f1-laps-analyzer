package analyzer

import (
	"math"
	"testing"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
)

// TestNewLapSeries_Validation перевіряє позитивні, негативні та граничні випадки конструктора.
func TestNewLapSeries_Validation(t *testing.T) {
	validLaps := []int{60000, 80000, 100000, 130000, 180000}

	tests := []struct {
		name      string
		driver    string
		laps      []int
		wantErr   bool
		wantCount int
	}{
		{
			name:      "коректні граничні значення часу кола (5 елементів)",
			driver:    "  Max Verstappen  ",
			laps:      validLaps,
			wantErr:   false,
			wantCount: 5,
		},
		{
			name:    "порожній параметр пілота після TrimSpace",
			driver:  "   ",
			laps:    validLaps,
			wantErr: true,
		},
		{
			name:    "недостатня кількість кіл (4 елементи)",
			driver:  "Charles Leclerc",
			laps:    []int{75000, 85000, 95000, 105000},
			wantErr: true,
		},
		{
			name:    "порожній зріз кіл",
			driver:  "Lando Norris",
			laps:    nil,
			wantErr: true,
		},
		{
			name:    "перевищено максимальну кількість кіл (101 елемент)",
			driver:  "Lewis Hamilton",
			laps:    makeSlice(101, 85000),
			wantErr: true,
		},
		{
			name:    "час кола менший за мінімум (59999 мс)",
			driver:  "Lewis Hamilton",
			laps:    []int{59999, 80000, 90000, 100000, 110000},
			wantErr: true,
		},
		{
			name:    "час кола більший за максимум (180001 мс)",
			driver:  "Lewis Hamilton",
			laps:    []int{70000, 80000, 90000, 100000, 180001},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewLapSeries(tc.driver, tc.laps)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("очікувалася помилка, але отримано nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}
			if len(series.Laps()) != tc.wantCount {
				t.Errorf("очікувана кількість %d, отримано %d", tc.wantCount, len(series.Laps()))
			}
		})
	}
}

// TestClassifyLap_Boundaries перевіряє точні межі категорій варіанта 17.
func TestClassifyLap_Boundaries(t *testing.T) {
	tests := []struct {
		name  string
		lapMs int
		want  LapCategory
	}{
		{name: "мінімальне дуже швидке", lapMs: 60000, want: CategoryVeryFast},
		{name: "верхня межа дуже швидкого", lapMs: 79999, want: CategoryVeryFast},
		{name: "нижня межа швидкого", lapMs: 80000, want: CategoryFast},
		{name: "верхня межа швидкого", lapMs: 99999, want: CategoryFast},
		{name: "нижня межа середнього", lapMs: 100000, want: CategoryMedium},
		{name: "верхня межа середнього", lapMs: 129999, want: CategoryMedium},
		{name: "нижня межа повільного", lapMs: 130000, want: CategorySlow},
		{name: "максимальне повільне", lapMs: 180000, want: CategorySlow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyLap(tc.lapMs)
			if got != tc.want {
				t.Errorf("ClassifyLap(%d): очікувалося %q, отримано %q", tc.lapMs, tc.want, got)
			}
		})
	}
}

// TestLapSeries_Analyze_StaticData перевіряє статистику, категорії та повтори на статичних даних.
func TestLapSeries_Analyze_StaticData(t *testing.T) {
	tests := []struct {
		name           string
		laps           []int
		wantSum        int
		wantMin        int
		wantMax        int
		wantAvg        float64
		wantCategories []CategoryStat
		wantDuplicates []DuplicateLap
	}{
		{
			name:    "набір з повторами та всіма 4 категоріями",
			laps:    []int{75000, 85000, 75000, 110000, 140000},
			wantSum: 485000,
			wantMin: 75000,
			wantMax: 140000,
			wantAvg: 97000.0,
			wantCategories: []CategoryStat{
				{Category: CategoryVeryFast, Count: 2},
				{Category: CategoryFast, Count: 1},
				{Category: CategoryMedium, Count: 1},
				{Category: CategorySlow, Count: 1},
			},
			wantDuplicates: []DuplicateLap{
				{LapTime: 75000, Count: 2},
			},
		},
		{
			name:    "набір без повторів (усі швидкі кола)",
			laps:    []int{80000, 82000, 84000, 86000, 88000},
			wantSum: 420000,
			wantMin: 80000,
			wantMax: 88000,
			wantAvg: 84000.0,
			wantCategories: []CategoryStat{
				{Category: CategoryVeryFast, Count: 0},
				{Category: CategoryFast, Count: 5},
				{Category: CategoryMedium, Count: 0},
				{Category: CategorySlow, Count: 0},
			},
			wantDuplicates: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewLapSeries("hamilton", tc.laps)
			if err != nil {
				t.Fatalf("неочікувана помилка створення серії: %v", err)
			}

			got := series.Analyze()

			if got.Sum != tc.wantSum {
				t.Errorf("Sum: очікувалося %d, отримано %d", tc.wantSum, got.Sum)
			}
			if got.Min != tc.wantMin {
				t.Errorf("Min: очікувалося %d, отримано %d", tc.wantMin, got.Min)
			}
			if got.Max != tc.wantMax {
				t.Errorf("Max: очікувалося %d, отримано %d", tc.wantMax, got.Max)
			}
			if math.Abs(got.Average-tc.wantAvg) > 1e-9 {
				t.Errorf("Average: очікувалося %.2f, отримано %.2f", tc.wantAvg, got.Average)
			}

			if len(got.Categories) != len(tc.wantCategories) {
				t.Fatalf("Categories len: очікувалося %d, отримано %d", len(tc.wantCategories), len(got.Categories))
			}
			for i := range tc.wantCategories {
				if got.Categories[i] != tc.wantCategories[i] {
					t.Errorf("Categories[%d]: очікувалося %+v, отримано %+v", i, tc.wantCategories[i], got.Categories[i])
				}
			}

			if len(got.Duplicates) != len(tc.wantDuplicates) {
				t.Fatalf("Duplicates len: очікувалося %d, отримано %d", len(tc.wantDuplicates), len(got.Duplicates))
			}
			for i := range tc.wantDuplicates {
				if got.Duplicates[i] != tc.wantDuplicates[i] {
					t.Errorf("Duplicates[%d]: очікувалося %+v, отримано %+v", i, tc.wantDuplicates[i], got.Duplicates[i])
				}
			}
		})
	}
}

// TestLapSeries_Immutability перевіряє, що зміна зовнішнього зрізу не ламає інваріанти структури.
func TestLapSeries_Immutability(t *testing.T) {
	input := []int{70000, 80000, 90000, 100000, 110000}
	series, err := NewLapSeries("verstappen", input)
	if err != nil {
		t.Fatalf("неочікувана помилка: %v", err)
	}

	input[0] = 1000
	exported := series.Laps()
	exported[1] = 2000

	actual := series.Laps()
	if actual[0] != 70000 || actual[1] != 80000 {
		t.Errorf("внутрішній стан LapSeries було змінено ззовні: %v", actual)
	}
}

// TestIntegration_FixedSeed перевіряє детерміновану інтеграцію з генератором варіанта 17.
func TestIntegration_FixedSeed(t *testing.T) {
	const (
		count  = 10
		driver = "hamilton"
		seed   = 42
	)

	values1, err := f1laps.GenerateWithSeed(count, driver, seed)
	if err != nil {
		t.Fatalf("помилка GenerateWithSeed: %v", err)
	}
	values2, err := f1laps.GenerateWithSeed(count, driver, seed)
	if err != nil {
		t.Fatalf("повторна помилка GenerateWithSeed: %v", err)
	}

	s1, err := NewLapSeries(driver, values1)
	if err != nil {
		t.Fatalf("помилка NewLapSeries: %v", err)
	}
	s2, err := NewLapSeries(driver, values2)
	if err != nil {
		t.Fatalf("помилка NewLapSeries: %v", err)
	}

	r1 := s1.Analyze()
	r2 := s2.Analyze()

	if r1.Sum != r2.Sum || r1.Min != r2.Min || r1.Max != r2.Max {
		t.Errorf("результати з однаковим seed відрізняються: %+v проти %+v", r1, r2)
	}
}

func makeSlice(n, val int) []int {
	res := make([]int, n)
	for i := range res {
		res[i] = val
	}
	return res
}

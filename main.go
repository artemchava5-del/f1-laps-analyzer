
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
)

const (
	minCount = 5
	maxCount = 100
	minLap   = 60000
	maxLap   = 180000
)

func main() {
	fmt.Println("=== Варіант 17. Час кола у Формулі-1 ===")
	fmt.Println("Показник: час кола | Одиниця вимірювання: мс | Діапазон: 60000-180000 мс")
	fmt.Println("Категорії: дуже швидке (<= 79999), швидке (80000-99999), середнє (100000-129999), повільне (>= 130000)")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	// Введення кількості: цикл повторює запит, доки значення не коректне
	count := 0
	for {
		fmt.Printf("Введіть кількість спостережень (%d-%d): ", minCount, maxCount)
		if !scanner.Scan() {
			fmt.Println("Введення завершено")
			return
		}
		text := strings.TrimSpace(scanner.Text())
		n, err := strconv.Atoi(text)
		if err != nil {
			fmt.Println("Помилка: введіть ціле число")
			continue
		}
		if n < minCount || n > maxCount {
			fmt.Printf("Помилка: кількість має бути від %d до %d\n", minCount, maxCount)
			continue
		}
		count = n
		break
	}

	// Введення пілота: рядок може містити кілька слів
	driver := ""
	for {
		fmt.Print("Введіть ім'я або ідентифікатор пілота (наприклад, hamilton): ")
		if !scanner.Scan() {
			fmt.Println("Введення завершено")
			return
		}
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			fmt.Println("Помилка: параметр пілота не може бути порожнім")
			continue
		}
		driver = text
		break
	}

	// Генерація даних і перевірка помилки до будь-яких обчислень
	values, err := f1laps.Generate(count, driver)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}

	// Перевірка кількості й діапазону кожного значення
	if len(values) != count {
		fmt.Printf("Помилка: очікувалося %d значень, отримано %d\n", count, len(values))
		return
	}
	for i, v := range values {
		if v < minLap || v > maxLap {
			fmt.Printf("Помилка: значення [%d] = %d виходить за межі [%d..%d] мс\n", i, v, minLap, maxLap)
			return
		}
	}

	fmt.Printf("\nПілот: %s\n", driver)
	fmt.Printf("Отриманий зріз (%d значень, мс): %v\n", len(values), values)

	// Статистика й категорії за один прохід
	sum := 0
	minVal := values[0]
	maxVal := values[0]

	categoryCounts := make(map[string]int)
	categoryOrder := []string{"дуже швидке", "швидке", "середнє", "повільне"}

	for _, v := range values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}

		var cat string
		switch {
		case v <= 79999:
			cat = "дуже швидке"
		case v <= 99999:
			cat = "швидке"
		case v <= 129999:
			cat = "середнє"
		default:
			cat = "повільне"
		}
		categoryCounts[cat]++
	}

	avg := float64(sum) / float64(len(values))

	fmt.Println("\n--- Статистика ---")
	fmt.Printf("Кількість кіл: %d\n", len(values))
	fmt.Printf("Сумарний час: %d мс\n", sum)
	fmt.Printf("Найшвидше коло (мінімум): %d мс\n", minVal)
	fmt.Printf("Найповільніше коло (максимум): %d мс\n", maxVal)
	fmt.Printf("Середній час кола: %.2f мс\n", avg)

	// Вивід категорій у порядку умови, а не в порядку обходу map
	fmt.Println("\n--- Розподіл за категоріями ---")
	categoryTotal := 0
	for _, cat := range categoryOrder {
		fmt.Printf("%-14s : %d\n", cat, categoryCounts[cat])
		categoryTotal += categoryCounts[cat]
	}
	if categoryTotal == len(values) {
		fmt.Println("Перевірка: сума частот дорівнює кількості значень")
	} else {
		fmt.Printf("УВАГА: сума частот %d не дорівнює кількості значень %d\n", categoryTotal, len(values))
	}

	// Спосіб 1: вкладені цикли, O(n^2)
	var dupVals1 []int
	var dupCnts1 []int
	for i := 0; i < len(values); i++ {
		// чи це значення вже траплялося раніше (тоді його вже пораховано)
		alreadyChecked := false
		for k := 0; k < i; k++ {
			if values[k] == values[i] {
				alreadyChecked = true
				break
			}
		}
		if alreadyChecked {
			continue
		}

		occurrences := 1
		for j := i + 1; j < len(values); j++ {
			if values[j] == values[i] {
				occurrences++
			}
		}
		if occurrences > 1 {
			dupVals1 = append(dupVals1, values[i])
			dupCnts1 = append(dupCnts1, occurrences)
		}
	}

	fmt.Println("\n--- Пошук повторів (Спосіб 1: вкладені цикли O(n^2)) ---")
	if len(dupVals1) == 0 {
		fmt.Println("Повторюваних значень не знайдено.")
	} else {
		for i := range dupVals1 {
			fmt.Printf("%d мс - %d раз(ів)\n", dupVals1[i], dupCnts1[i])
		}
	}

	// Спосіб 2: частотний map, O(n)
	freq := make(map[int]int)
	for _, v := range values {
		freq[v]++
	}

	var dupVals2 []int
	var dupCnts2 []int
	seen := make(map[int]bool)
	for _, v := range values {
		if freq[v] > 1 && !seen[v] {
			dupVals2 = append(dupVals2, v)
			dupCnts2 = append(dupCnts2, freq[v])
			seen[v] = true
		}
	}

	fmt.Println("\n--- Пошук повторів (Спосіб 2: частотний словник map O(n)) ---")
	if len(dupVals2) == 0 {
		fmt.Println("Повторюваних значень не знайдено.")
	} else {
		for i := range dupVals2 {
			fmt.Printf("%d мс - %d раз(ів)\n", dupVals2[i], dupCnts2[i])
		}
	}

	// Порівняння результатів двох способів
	same := len(dupVals1) == len(dupVals2)
	if same {
		for i := range dupVals1 {
			if dupVals1[i] != dupVals2[i] || dupCnts1[i] != dupCnts2[i] {
				same = false
				break
			}
		}
	}
	fmt.Println()
	if same {
		fmt.Println("Перевірка: обидва способи дали однаковий результат")
	} else {
		fmt.Println("УВАГА: результати двох способів розходяться")
	}
}
package analyzer
 
import	"encoding/json"

type DuplicateItem struct {
	Milliseconds int `json:"milliseconds"`
	Count        int `json:"count"`
}

// FindDuplicatesNested шукає повтори вкладеними циклами у порядку першої появи
func FindDuplicatesNested(laps []int) []DuplicateItem {
	result := []DuplicateItem{} // порожній зріз, щоб у JSON було [], а не null

	for i := 0; i < len(laps); i++ {
		// Перевіряємо, чи це перша поява значення laps[i]
		seenBefore := false
		for k := 0; k < i; k++ {
			if laps[k] == laps[i] {
				seenBefore = true
				break
			}
		}
		if seenBefore {
			continue
		}

		// Рахуємо загальну кількість входжень у масиві
		count := 0
		for j := 0; j < len(laps); j++ {
			if laps[j] == laps[i] {
				count++
			}
		}

		if count > 1 {
			result = append(result, DuplicateItem{
				Milliseconds: laps[i],
				Count:        count,
			})
		}
	}

	return result
}

// VerifyDuplicates звіряє час, кількість та порядок результатів двох алгоритмів
func VerifyDuplicates(nested []DuplicateItem, fromMap []DuplicateLap) bool {
	if len(nested) != len(fromMap) {
		return false
	}
	for i := range nested {
		if nested[i].Milliseconds != fromMap[i].LapTime || nested[i].Count != fromMap[i].Count {
			return false
		}
	}
	return true
}
type VerificationReport struct {
	Match      bool            `json:"match"`
	Duplicates []DuplicateItem `json:"duplicates"`
}

func MarshalVerificationReport(match bool, duplicates []DuplicateItem) ([]byte, error) {
	if duplicates == nil {
		duplicates = []DuplicateItem{}
	}
	rep := VerificationReport{
		Match:      match,
		Duplicates: duplicates,
	}
	return json.MarshalIndent(rep, "", "  ")
}
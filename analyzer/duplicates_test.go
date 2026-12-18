package analyzer

import (
	"reflect"
	"testing"
	
)

func TestFindDuplicatesNested(t *testing.T) {
	tests := []struct {
		name     string
		laps     []int
		expected []DuplicateItem
	}{
		{
			name: "with duplicates in order of first appearance",
			laps: []int{90507, 60000, 90507, 120000, 60000, 180000, 90507},
			expected: []DuplicateItem{
				{Milliseconds: 90507, Count: 3},
				{Milliseconds: 60000, Count: 2},
			},
		},
		{
			name:     "five distinct times without duplicates",
			laps:     []int{90507, 60000, 120000, 180000, 210000},
			expected: []DuplicateItem{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := FindDuplicatesNested(tc.laps)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Errorf("got %+v, want %+v", got, tc.expected)
			}
		})
	}
}
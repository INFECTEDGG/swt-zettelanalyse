package application

import (
	"fmt"

	"Zettelanalyse/model"
)

func ZettelperMonat(zettel []model.Zettel, year string) []int {
	count := make([]int, 0, 12)
	for month := 1; month <= 12; month++ {
		// Monat zweistellig machen: 1 -> "01", 11 -> "11"
		search := fmt.Sprintf("%s%02d", year, month)
		result := sumZettelMonth(zettel, search)
		count = append(count, len(result))
	}
	return count
}

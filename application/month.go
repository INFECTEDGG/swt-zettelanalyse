package application

import (
	"fmt"

	"Zettelanalyse/model"
)

// ZettelInMonth gibt alle Zettel zurück, die im angegebenen Jahr und Monat erstellt wurden (Issue #7).
// month geht von 1 (Januar) bis 12 (Dezember).
func ZettelInMonth(zettel []model.Zettel, year int, month int) []model.Zettel {
	if month < 1 || month > 12 {
		return nil
	}
	yearMonth := fmt.Sprintf("%04d%02d", year, month)
	return sumZettelMonth(zettel, yearMonth)
}

func sumZettelMonth(zettel []model.Zettel, month string) []model.Zettel {
	result := []model.Zettel{}
	for _, z := range zettel {

		timestamp := z.Published
		if timestamp == "" {
			timestamp = z.ID // Fallback auf die ID, falls Published leer ist
		}
		if len(timestamp) < 6 {
			continue
		}
		if timestamp[0:6] == month {
			result = append(result, z)
		}
	}
	return result
}

package application

import (
	"sort"

	"Zettelanalyse/model"
)

// Years gibt alle Jahre zurueck, in denen Zettel erstellt wurden,
// aufsteigend sortiert, z. B. ["2025", "2026"].
func Years(zettel []model.Zettel) []string {
	// Map als "Menge": jedes Jahr nur einmal merken
	found := map[string]bool{}
	for _, z := range zettel {
		timestamp := z.Published
		if timestamp == "" {
			timestamp = z.ID
		}
		if len(timestamp) < 4 {
			continue
		}
		found[timestamp[0:4]] = true
	}

	// Jahre aus der Map in eine Liste uebernehmen
	years := []string{}
	for year := range found {
		years = append(years, year)
	}

	// aufsteigend sortieren (wie list.sort() in Python)
	sort.Strings(years)
	return years
}

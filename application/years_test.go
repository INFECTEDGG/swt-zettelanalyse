package application

import (
	"testing"

	"Zettelanalyse/model"
)

func TestYears(t *testing.T) {
	zettel := []model.Zettel{
		{ID: "20251118090000"},
		{ID: "20261111103000"},
		{ID: "20261118090000"},
		{ID: "123"},
	}

	years := Years(zettel)

	if len(years) != 2 {
		t.Fatal("erwartet 2 Jahre, bekommen:", years)
	}
	if years[0] != "2025" || years[1] != "2026" {
		t.Error("falsche Reihenfolge:", years)
	}
}

func TestZettelperMonat(t *testing.T) {
	zettel := []model.Zettel{
		{ID: "20260105080000"},
		{ID: "20261111103000"},
		{ID: "20261118090000"},
		{ID: "20251118090000"},
	}

	count := ZettelperMonat(zettel, "2026")

	if len(count) != 12 {
		t.Fatal("erwartet 12 Monate, bekommen:", len(count))
	}
	if count[0] != 1 {
		t.Error("Januar: erwartet 1, bekommen:", count[0])
	}
	if count[10] != 2 {
		t.Error("November: erwartet 2, bekommen:", count[10])
	}
	if count[1] != 0 {
		t.Error("Februar: erwartet 0, bekommen:", count[1])
	}
}

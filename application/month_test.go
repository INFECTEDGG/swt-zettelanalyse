package application

import (
	"testing"

	"Zettelanalyse/model"
)

func TestZettelInMonth(t *testing.T) {
	zettel := []model.Zettel{
		{ID: "20261101120000", Published: "20261118090000"},
		{ID: "20261105080000"},
		{ID: "20261101090000", Published: "20261201090000"},
		{ID: "20251118090000"},
		{ID: "123"},
	}

	result := ZettelInMonth(zettel, 2026, 11)

	if len(result) != 2 {
		t.Fatal("erwartet 2 Zettel, bekommen:", result)
	}
	if result[0].ID != "20261101120000" || result[1].ID != "20261105080000" {
		t.Error("falsche Zettel:", result)
	}
}

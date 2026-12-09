package application

import "Zettelanalyse/model"

// ZettelQuelle gets implemented by the data layer (data.ZettelstoreClient).
type ZettelQuelle interface {
	GetZettel() ([]model.Zettel, error)
}

// LadeZettel receives all Zettel from the source and removes the system Zettel.
func LoadZettel(q ZettelQuelle) ([]model.Zettel, error) {
	all, err := q.GetZettel()
	if err != nil {
		return nil, err
	}
	var result []model.Zettel
	for _, z := range all {
		if !systemzettel(z.ID) {
			result = append(result, z)
		}
	}
	Wtemp(result)
	return result, nil
}

// Systemzettel and manual have IDs with 0000..., the start page has ID 00010000000000.
func systemzettel(id string) bool {
	return id <= "00010000000000"
}

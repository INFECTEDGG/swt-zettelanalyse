package application

import "Zettelanalyse/model"

// ZettelQuelle wird von der Datenschicht implementiert (data.ZettelstoreClient).
type ZettelQuelle interface {
	GetZettel() ([]model.Zettel, error)
}

// LadeZettel holt alle Zettel aus der Quelle und entfernt die Systemzettel.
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

// Systemzettel und Handbuch haben IDs mit 0000..., die Startseite 00010000000000.
func systemzettel(id string) bool {
	return id <= "00010000000000"
}

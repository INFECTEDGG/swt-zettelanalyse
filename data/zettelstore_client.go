package data

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"Zettelanalyse/model"

	"t73f.de/r/zsc/client"
)

// ZettelstoreClient provides read-only access to the Zettelstore.
type ZettelstoreClient struct {
	client          *client.Client
	AbDatum         string // nur Zettel ab diesem Datum (JJJJMMTT), leer = alle
	mu              sync.Mutex
	zettels         []model.Zettel
	latestPublished string
}

// NewZettelstoreClient creates a client for the given server address.
func NewZettelstoreClient(address string) *ZettelstoreClient {
	address = strings.TrimRight(strings.TrimSpace(address), "/")

	serverURL, err := url.Parse(address)
	if err != nil {
		panic(fmt.Errorf("invalid Zettelstore address: %w", err))
	}

	return &ZettelstoreClient{
		client: client.NewClient(serverURL),
	}
}

// GetZettel retrieves all zettel IDs, titles, and tags.
func (c *ZettelstoreClient) GetZettel() ([]model.Zettel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := "ORDER REVERSE published"
	if c.latestPublished != "" {
		query += " published>" + c.latestPublished
	}
	_, _, results, err := c.client.QueryZettelData(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve zettel list: %w", err)
	}

	for _, entry := range results {
		id := entry.ID.String()
		title := strings.TrimSpace(entry.Meta["title"])
		if title == "" {
			title = id
		}

		zettel := model.Zettel{
			ID:        id,
			Title:     title,
			Tags:      strings.Fields(entry.Meta["tags"]),
			Created:   entry.Meta["created"],
			Modified:  entry.Meta["modified"],
			Published: entry.Meta["published"],
		}

		replaced := false
		for i := range c.zettels {
			if c.zettels[i].ID == zettel.ID {
				c.zettels[i] = zettel
				replaced = true
				break
			}
		}
		if !replaced {
			c.zettels = append(c.zettels, zettel)
		}

		if zettel.Published > c.latestPublished {
			c.latestPublished = zettel.Published
		}
	}
	zettels := make([]model.Zettel, len(c.zettels))
	copy(zettels, c.zettels)
	return zettels, nil
}

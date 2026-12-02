package main

import (
	"flag"

	"Zettelanalyse/application"
	"Zettelanalyse/data"
	"Zettelanalyse/gui"
)

func main() {
	// Allow the Zettelstore address to be configured at startup.
	address := flag.String(
		"adresse",
		"http://localhost:23123",
		"Adresse des Zettelstores",
	)
	flag.Parse()

	// Create the Zettelstore client.
	source := data.NewZettelstoreClient(*address)

	// Start the graphical user interface.
	gui.StartWindow(source, *address, func(newAddress string) application.ZettelQuelle {
		return data.NewZettelstoreClient(newAddress)
	})
}

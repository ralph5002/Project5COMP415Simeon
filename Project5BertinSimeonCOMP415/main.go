package main

import (
	"flag"
	"fmt"
	"log"

	"Project4BertinSimeon/database"
	"Project4BertinSimeon/gui"
)

func main() {
	buildOnly := flag.Bool("build-db", false, "Rebuild economic_data.db from Excel spreadsheets and exit")
	flag.Parse()

	if *buildOnly {
		if err := database.BuildDatabaseFromWorkbooks("database/economic_data.db"); err != nil {
			log.Fatalf("Failed to build database: %v", err)
		}
		fmt.Println("Successfully built economic_data.db")
		return
	}

	db, cleanup, err := database.OpenEmbeddedDB()
	if err != nil {
		log.Fatalf("Failed to open embedded database: %v", err)
	}
	defer cleanup()

	gui.RunGUI(db)
}

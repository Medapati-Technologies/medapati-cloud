package main

import (
	"fmt"
	"os"

	"github.com/medapati-cloud/medapati-cloud/pkg/database/migration"
)

func main() {
	if err := migration.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Migration failed: %v\n", err)
		os.Exit(1)
	}
}

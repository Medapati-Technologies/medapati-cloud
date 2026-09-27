package services

import (
	"database/sql"

	"github.com/medapati-cloud/medapati-cloud/pkg/database"
)

func ConnectToDatabase(config database.Config) (*sql.DB, error) {
	return database.Connect(config)
}

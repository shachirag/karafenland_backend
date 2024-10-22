package app

import (
	"karafenland_backend/config"
	"karafenland_backend/database"
)

func SetupAndRunApp() error {
	err := config.LoadENV()
	if err != nil {
		return err
	}

	err = database.SetupAWSClient()
	if err != nil {
		return err
	}

	return nil
}

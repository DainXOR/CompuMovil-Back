package configs

import (
	"errors"
	"os"

	"github.com/DainXOR/go-logger"
)

type DatabaseConfigs struct {
	Type             string
	Name             string
	ConnectionString string
}

// LoadDBConfig loads the database configuration from environment variables
// and sets the default values if not found. It also sets the database type.
func (c *DatabaseConfigs) FromEnv() error {
	var present bool
	var err error

	c.Type, present = os.LookupEnv("DB_TYPE")
	if !present {
		logger.Error("Database type is not set in environment variables")
		err = errors.New("Database type is not set")
	}
	logger.Debug("Using database type:", c.Type)

	c.ConnectionString, present = os.LookupEnv(c.Type + "_STRING")
	if !present {
		logger.Error("Database connection string is not set in environment variables")
		err = errors.New("Database connection string is not set")
	}
	logger.Debug("Using database connection string:", c.ConnectionString)

	c.Name, present = os.LookupEnv("DB_NAME")
	if !present {
		logger.Error("Database name is not set in environment variables")
		err = errors.New("Database name is not set")

	} else {
		dbEnvName := App.Environment()

		// In case of debug mode, use development database
		if dbEnvName == App.Mode().Debug() {
			dbEnvName = App.Mode().Development()
		}

		c.Name = c.Name + "-" + dbEnvName
		logger.Debug("Using database name:", c.Name)
	}

	if err != nil {
		c = &DatabaseConfigs{}
	}
	return err
}

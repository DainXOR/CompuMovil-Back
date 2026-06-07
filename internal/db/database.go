package db

import (
	"errors"

	"github.com/DainXOR/CompuMovil-Back/internal/configs"
	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/datatypes"
	"github.com/DainXOR/go-utils/stringx"
)

type Manager struct {
	configs  configs.DatabaseConfigs
	accessor InterfaceDBAccessor
}

var accessors = make(map[string]InterfaceDBAccessor)

func Create() *Manager {
	return &Manager{}
}

func (manager *Manager) LoadEnv() error {
	if err := manager.configs.FromEnv(); err != nil {
		logger.Error("Failed to load DB config from environment:", err)
		return err
	}

	return nil
}

// DefineAccessor registers a new database accessor for a given database type
func (manager *Manager) DefineAccessor(dbType string, accessor InterfaceDBAccessor) error {
	if dbType == "" {
		logger.Error("Database type is empty")
		return errors.New("Database type is empty")
	}
	if accessor == nil {
		logger.Error("Database accessor is nil")
		return errors.New("Database accessor is nil")
	}

	dbType = stringx.ToScreamingSnakeCase(dbType)
	logger.Debug("Defining database accessor for type:", dbType)
	if _, exists := accessors[dbType]; exists {
		logger.Warning("Overwriting existing accessor for type:", dbType)
	}
	accessors[dbType] = accessor

	return nil
}

// ReloadConnection reloads the database connection using the current configs
func (manager *Manager) ReloadConnection() error {
	manager.Close()

	if err := manager.Start(); err != nil {
		logger.Error("Failed to reload DB connection:", err)
		return err
	}
	return nil
}

// ReloadConnection reloads the database connection using the current environment variables
func (manager *Manager) ReloadConnectionWithEnv() error {
	manager.Close()
	if err := manager.LoadEnv(); err != nil {
		logger.Error("Failed to load DB config from environment:", err)
		return err
	}
	if err := manager.Start(); err != nil {
		logger.Error("Failed to reload DB connection:", err)
		return err
	}
	return nil
}

/*
	Database accessor management
*/

func (manager *Manager) Use(db InterfaceDBAccessor) *Manager {
	manager.accessor = db
	return manager
}

/*
	Database connection management
*/

func (manager *Manager) Start() error {
	if manager.accessor == nil {
		if len(accessors) == 0 || accessors[manager.configs.Type] == nil {
			logger.Error("Database accessor is not registered for type", manager.configs.Type)
			return errors.New("database accessor not registered for type " + manager.configs.Type)
		}
		manager.accessor = accessors[manager.configs.Type]
	}

	if manager.configs.ConnectionString == "" || manager.configs.Name == "" {
		logger.Error("Database connection string or name is not set")
		return errors.New("Database connection string or name is not set")
	}

	logger.Debug("Connecting to database:", manager.configs.Name)
	logger.Debug("Using connection string:", manager.configs.ConnectionString)
	logger.Debug("Using accessor type:", manager.configs.Type)
	return manager.accessor.Connect(manager.configs.Name, manager.configs.ConnectionString)
}
func (manager *Manager) ConnectTo(dbName, connectionString string) error {
	manager.configs.ConnectionString = connectionString
	manager.configs.Name = dbName

	return manager.Start()
}
func (manager *Manager) ConnectOnce(dbName, connectionString string) error {
	if manager.accessor == nil {
		logger.Error("Database accessor is not set")
		return errors.New("Database accessor is not set")
	}

	return manager.accessor.Connect(dbName, connectionString)
}

/*
	Database operations
*/

func (manager *Manager) InsertOne(document ModelInterface) datatypes.Result[OID] {
	return manager.accessor.InsertOne(document)
}
func (manager *Manager) InsertMany(documents ...ModelInterface) datatypes.Result[[]OID] {
	return manager.accessor.InsertMany(documents...)
}

func (manager *Manager) FindOne(filter any, result ModelInterface) datatypes.Result[ModelInterface] {
	return manager.accessor.FindOne(filter, result)
}
func (manager *Manager) FindAll(filter any, result ModelInterface) datatypes.Result[[]ModelInterface] {
	return manager.accessor.FindMany(filter, result)
}

func (manager *Manager) UpdateOne(filter any, update ModelInterface) error {
	return manager.accessor.UpdateOne(filter, update)
}
func (manager *Manager) UpdateMany(filter any, update ModelInterface) error {
	return manager.accessor.UpdateMany(filter, update)
}

func (manager *Manager) PatchOne(filter any, update ModelInterface) error {
	return manager.accessor.PatchOne(filter, update)
}
func (manager *Manager) PatchMany(filter any, update ModelInterface) error {
	return manager.accessor.PatchMany(filter, update)
}

func (manager *Manager) SoftDeleteOne(filter any, model ModelInterface) error {
	return manager.accessor.SoftDeleteOne(filter, model)
}
func (manager *Manager) SoftDeleteMany(filter any, model ModelInterface) error {
	return manager.accessor.SoftDeleteMany(filter, model)
}

func (manager *Manager) PermanentDeleteOne(filter any, model ModelInterface) error {
	return manager.accessor.PermanentDeleteOne(filter, model)
}
func (manager *Manager) PermanentDeleteMany(filter any, model ModelInterface) error {
	return manager.accessor.PermanentDeleteMany(filter, model)
}

// Migrate performs database migrations for the provided models
// It uses the gorm library to automatically migrate the models to the database
func (manager *Manager) Migrate(models ...ModelInterface) error {
	logger.Info("Starting migrations")

	if err := manager.accessor.Migrate(models...); err != nil {
		logger.Error("Migration failed:", err)
		return err
	}

	logger.Info("Migrations completed")
	return nil
}

func (manager *Manager) Close() error {
	if manager.accessor == nil {
		logger.Error("Database accessor is not set")
		return errors.New("Database accessor is not set")
	}

	return manager.accessor.Disconnect()
}

// NextSequence delegates to the accessor to atomically increment named counters.
func (manager *Manager) NextSequence(name string) (int64, error) {
	if manager.accessor == nil {
		return 0, errors.New("database accessor is not set")
	}

	// The accessor implements NextSequence as part of InterfaceDBAccessor
	return manager.accessor.NextSequence(name)
}

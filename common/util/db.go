package util

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/amanhigh/go-fun/models"
	"github.com/amanhigh/go-fun/models/common"
	"github.com/amanhigh/go-fun/models/config"
	"github.com/glebarez/sqlite"

	// mysql driver required for database/sql
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	migratedb "github.com/golang-migrate/migrate/v4/database/mysql"
	migratedbpostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/rs/zerolog/log"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

func CreateDb(cfg config.Db) (db *gorm.DB, err error) {
	/* Create Test DB or connect to provided DB */
	if cfg.DbType == models.SQLITE {
		db, err = CreateTestDb(cfg.LogLevel)
	} else {
		db, err = ConnectDb(cfg)
	}

	/* Tracing */
	if err == nil {
		// https://github.com/uptrace/opentelemetry-go-extra/tree/main/otelgorm
		err = db.Use(otelgorm.NewPlugin())
	}

	/* Migrate DB */
	if err == nil && cfg.AutoMigrate {
		err = runCreateDbMigrations(db, cfg)
	}
	return
}

// runCreateDbMigrations runs GoMigrate migrations when a source is provided.
// migrate.ErrNoChange is ignored, matching CreateDb's previous inline behavior.
func runCreateDbMigrations(db *gorm.DB, cfg config.Db) (err error) {
	/* GoMigrate if Source is Provided */
	if cfg.MigrationSource == "" {
		return nil
	}

	sqlDB, err := db.DB()
	if err != nil {
		return
	}

	driver, dbName, err := createMigrationDriver(sqlDB, db.Name())
	if err != nil {
		return
	}

	source, err := iofs.New(os.DirFS(cfg.MigrationSource), ".")
	if err != nil {
		return
	}

	m, err := migrate.NewWithInstance("iofs", source, dbName, driver)
	if err != nil {
		return
	}

	if err = m.Up(); err == nil {
		log.Info().Str("Source", cfg.MigrationSource).Str("DB", dbName).Msg("Migration Complete")
	} else if errors.Is(err, migrate.ErrNoChange) {
		// Ignore No Change
		err = nil
	}
	return
}

func MustCreateDb(cfg config.Db) *gorm.DB {
	db, err := CreateDb(cfg)
	if err != nil {
		// BUG: [HIGH] Database initialization errors are swallowed, allowing callers to dereference a nil database or continue after failed migrations.
		log.Error().Any("DbConfig", cfg).Err(err).Msg("Failed To Setup DB")
	}
	return db
}

func ConnectDb(cfg config.Db) (db *gorm.DB, err error) {
	// BUG: [HIGH] Database connection, migration and failure logs expose credentials through unredacted connection URLs and configuration.
	log.Info().Str("DBType", cfg.DbType).Str("Url", cfg.Url).Msg("Connecting to DB")

	var dialector gorm.Dialector

	switch strings.ToLower(cfg.DbType) {
	case models.POSTGRES:
		dialector = postgres.Open(cfg.Url)
	case models.MYSQL:
		dialector = mysql.Open(cfg.Url)
	default:
		return nil, fmt.Errorf("unsupported db type: %s", cfg.DbType)
	}

	if db, err = gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(cfg.LogLevel)}); err == nil {
		/** Print SQL */
		// db.LogMode(true)

		if sqlDb, err := db.DB(); err == nil {
			sqlDb.SetMaxIdleConns(cfg.MaxIdle)
			sqlDb.SetMaxOpenConns(cfg.MaxOpen)
		}
	}
	return
}

// CreateTestDb creates an in-memory SQLite test database.
// Faster CGO Implementation - https://github.com/go-gorm/sqlite
func CreateTestDb(level logger.LogLevel) (db *gorm.DB, err error) {
	// Use Log Level 4 for Debug, 3 for Warnings, 2 for Errors
	// Can use /tmp/gorm.db for file base Db
	// _pragma=foreign_keys(1) enables FK enforcement on every connection from the pool.
	db, err = gorm.Open(sqlite.Open("file:memdb1?mode=memory&cache=shared&_pragma=foreign_keys(1)"), &gorm.Config{Logger: logger.Default.LogMode(level)})
	return
}

// CreateSqliteDb opens a file-based SQLite database with WAL mode enabled.
// Use CreateTestDb for in-memory test databases instead.
func CreateSqliteDb(dbPath string, level logger.LogLevel) (db *gorm.DB, err error) {
	// _pragma=foreign_keys(1) enables FK enforcement on every connection from the pool.
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", dbPath)
	if db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(level)}); err != nil {
		err = fmt.Errorf("failed to open sqlite db at %s: %w", dbPath, err)
		return
	}

	// Enable WAL mode for better concurrent read performance
	if err = db.Exec("PRAGMA journal_mode=WAL").Error; err != nil {
		err = fmt.Errorf("failed to enable WAL mode: %w", err)
	}
	return
}

func CreateMysqlConnection(username, password, host, dbName string, port int) (db *sql.DB, err error) {
	url := BuildMysqlURL(username, password, host, dbName, port)
	db, err = sql.Open("mysql", url)
	return
}

func BuildMysqlURL(username, password, host, dbName string, port any) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%v)/%s?charset=utf8&parseTime=True&loc=Local", username, password, host, port, dbName)
}

// GormErrorMapper maps GORM database errors to common HTTP errors.
//
// It takes an error as a parameter and returns a common.HttpError.
func GormErrorMapper(err error) common.HttpError {
	// Doesn't Need State hence placed in Util.
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return common.ErrNotFound
	}
	// Handle constraint violations (duplicate unique constraints)
	if strings.Contains(err.Error(), "constraint failed") || strings.Contains(err.Error(), "UNIQUE constraint") {
		return common.ErrEntityExists
	}
	return common.NewServerError(err)
}

// SortOptions defines the parameters for standardizing repository sort behavior.
// Each repository provides its own field map and defaults.
type SortOptions struct {
	// SortBy is the API-level sort-by field from the query (e.g. "ticker", "created_at").
	SortBy string
	// SortOrder is the direction from the query (asc/desc).
	SortOrder common.SortOrder
	// DefaultSortBy is used when SortBy is empty (e.g. "created_at", "ticker").
	DefaultSortBy string
	// DefaultSortOrder is the direction used with DefaultSortBy.
	DefaultSortOrder common.SortOrder
	// SortFieldMap maps API field names to DB column names (e.g. "ticker" -> "external_id").
	SortFieldMap map[string]string
}

// ApplySort applies a standard GORM order clause to the given query using SortOptions.
// It resolves API sort-by fields to DB column names, applies the default when SortBy is empty,
// and sets the correct ascending/descending direction.
//
// When SortBy is empty, the utility uses DefaultSortBy and DefaultSortOrder, so any supplied
// SortOrder on the options struct is ignored in this case. Only when SortBy is non-empty does
// the SortOrder field take effect.
//
// Returns the query unchanged when both SortBy and DefaultSortBy are empty.
func ApplySort(tx *gorm.DB, options SortOptions) *gorm.DB {
	sortBy := options.SortBy
	sortOrder := options.SortOrder

	// Use defaults when no explicit SortBy is provided
	if sortBy == "" {
		sortBy = options.DefaultSortBy
		sortOrder = options.DefaultSortOrder
	}

	// No sort to apply
	if sortBy == "" {
		return tx
	}

	// Map API sort-by field name to DB column name
	if dbColumn, ok := options.SortFieldMap[sortBy]; ok {
		sortBy = dbColumn
	}

	desc := sortOrder == common.SortOrderDesc
	return tx.Order(clause.OrderByColumn{
		Column: clause.Column{Name: sortBy},
		Desc:   desc,
	})
}

/*
Transaction Handling
*/
func Tx(c context.Context) (tx *gorm.DB) {
	if c != nil {
		// Check If Context Has Tx
		if value := c.Value(models.ContextTx); value != nil {
			// Extract and Return
			if tx, ok := value.(*gorm.DB); ok {
				return tx
			}
			log.Warn().
				Str("ActualType", fmt.Sprintf("%T", value)).
				Msg("Invalid type in context. Expected *gorm.DB")
		} else {
			log.Trace().Msg("Missing Transaction In Context")
		}
	} else {
		log.Debug().Msg("Nil Context Passed")
	}
	return
}

// createMigrationDriver creates appropriate migration driver based on database type
func createMigrationDriver(sqlDB *sql.DB, dbType string) (database.Driver, string, error) {
	switch dbType {
	case "sqlite":
		driver, err := sqlite3.WithInstance(sqlDB, &sqlite3.Config{})
		if err != nil {
			return nil, "", fmt.Errorf("failed to create sqlite driver: %w", err)
		}
		return driver, "sqlite3", nil
	case "mysql":
		driver, err := migratedb.WithInstance(sqlDB, &migratedb.Config{})
		if err != nil {
			return nil, "", fmt.Errorf("failed to create mysql driver: %w", err)
		}
		return driver, "mysql", nil
	case "postgres":
		driver, err := migratedbpostgres.WithInstance(sqlDB, &migratedbpostgres.Config{})
		if err != nil {
			return nil, "", fmt.Errorf("failed to create postgres driver: %w", err)
		}
		return driver, "postgres", nil
	default:
		return nil, "", fmt.Errorf("unsupported database type: %s", dbType)
	}
}

// RunMigrations runs all pending migrations using an existing GORM DB instance.
// Supports SQLite, MySQL, and PostgreSQL databases.
// Requires explicit migration directory path.
func RunMigrations(db *gorm.DB, migrationFS embed.FS, migrationDir string) error {
	// Validate migration directory parameter
	if migrationDir == "" {
		return fmt.Errorf("migration directory cannot be empty")
	}

	// Get underlying SQL DB and create migration source
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB from gorm: %w", err)
	}

	source, err := iofs.New(migrationFS, migrationDir)
	if err != nil {
		return fmt.Errorf("failed to create migration source: %w", err)
	}

	// Create database-specific driver
	dbDialector := db.Dialector
	driver, databaseName, err := createMigrationDriver(sqlDB, dbDialector.Name())
	if err != nil {
		return err
	}

	// Run migrations
	m, err := migrate.NewWithInstance("iofs", source, databaseName, driver)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migration failed: %w", err)
	}

	// Log migration version
	version, dirty, _ := m.Version()
	log.Info().Uint("version", version).Bool("dirty", dirty).Msg("Migrations applied")
	return nil
}

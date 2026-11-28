package database

import (
	"log/slog"
	"time"

	"github.com/jonathanCaamano/inventory-back/internal/config"
	"github.com/jonathanCaamano/inventory-back/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	maxRetries    = 5
	retryInterval = 3 * time.Second
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	logLevel := logger.Error
	if !cfg.IsProduction() {
		logLevel = logger.Warn
	}

	var db *gorm.DB
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err = gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
			Logger: logger.Default.LogMode(logLevel),
		})
		if err == nil {
			sqlDB, pingErr := db.DB()
			if pingErr == nil {
				pingErr = sqlDB.Ping()
			}
			if pingErr == nil {
				break
			}
			err = pingErr
		}
		if attempt < maxRetries {
			slog.Warn("database connection failed, retrying",
				slog.Int("attempt", attempt),
				slog.Duration("next_retry", retryInterval),
				slog.String("error", err.Error()),
			)
			time.Sleep(retryInterval)
		}
	}
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	slog.Info("database connected")
	return db, nil
}

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.ContactOption{},
		&models.Product{},
		&models.Contact{},
		&models.ProductImage{},
		&models.RefreshToken{},
	); err != nil {
		return err
	}
	if err := runCompatMigrations(db); err != nil {
		return err
	}
	return migrateCategoriesToContacts(db)
}

// newCategories is the fixed set of product categories introduced when the
// previous categories became the contacts catalog.
var newCategories = []string{
	"Pequeño electrodoméstico",
	"Electrodoméstico",
	"TV",
	"Gama marrón",
	"Gama blanca",
}

// migrateCategoriesToContacts runs once: the existing categories are copied
// into contact_options (keeping their IDs), each product's category becomes
// its contact, the old categories are soft-deleted and the new categories are
// created. Completion is recorded in app_migrations so it never runs twice.
func migrateCategoriesToContacts(db *gorm.DB) error {
	const marker = "categories_to_contacts"
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS app_migrations (
		name TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`).Error; err != nil {
		return err
	}
	var count int64
	if err := db.Table("app_migrations").Where("name = ?", marker).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	return db.Transaction(func(tx *gorm.DB) error {
		stmts := []string{
			`INSERT INTO contact_options (id, name, description, created_at, updated_at)
			 SELECT id, name, description, created_at, now() FROM categories WHERE deleted_at IS NULL`,
			`UPDATE products SET contact_option_id = category_id, category_id = NULL
			 WHERE category_id IS NOT NULL
			   AND category_id IN (SELECT id FROM contact_options)`,
			// Rename before soft-deleting so the unique name index does not
			// block re-creating a category with the same name.
			`UPDATE categories SET name = name || ' (migrado ' || id || ')', deleted_at = now()
			 WHERE deleted_at IS NULL`,
		}
		for _, stmt := range stmts {
			if err := tx.Exec(stmt).Error; err != nil {
				return err
			}
		}
		for _, name := range newCategories {
			if err := tx.Create(&models.Category{Name: name}).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec(`INSERT INTO app_migrations (name) VALUES (?)`, marker).Error; err != nil {
			return err
		}
		slog.Info("migrated categories to contacts catalog")
		return nil
	})
}

// runCompatMigrations applies one-off SQL changes that AutoMigrate cannot
// handle (e.g. relaxing constraints on existing columns).
func runCompatMigrations(db *gorm.DB) error {
	stmts := []string{
		// contacts.subdato was previously NOT NULL; the field is no longer
		// part of the API so new inserts omit it — make it nullable.
		`ALTER TABLE contacts ALTER COLUMN subdato DROP NOT NULL`,
		// Give existing products without a status the default value.
		`UPDATE products SET status = 'en_progreso' WHERE status = '' OR status IS NULL`,
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			// Log but don't fail — statement may already be applied.
			slog.Warn("compat migration skipped", slog.String("stmt", stmt), slog.String("error", err.Error()))
		}
	}
	return nil
}

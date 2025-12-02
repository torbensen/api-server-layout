package data

import (
	"context"
	"database/sql"
	"time"

	"api-server-layout/internal/conf"
	"api-server-layout/internal/data/ent"
	"api-server-layout/internal/data/ent/migrate"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

// NewEntClient creates a new ent client based on database configuration
func NewEntClient(c *conf.Data, logger log.Logger) (*ent.Client, func(), error) {
	helper := log.NewHelper(logger)

	drv, err := entsql.Open(c.Database.Driver, c.Database.Source)
	if err != nil {
		helper.Errorf("failed opening connection to database: %v", err)
		return nil, nil, err
	}

	// Set connection pool settings
	db := drv.DB()
	if c.Database.MaxIdleConns > 0 {
		db.SetMaxIdleConns(int(c.Database.MaxIdleConns))
	}
	if c.Database.MaxOpenConns > 0 {
		db.SetMaxOpenConns(int(c.Database.MaxOpenConns))
	}
	if c.Database.ConnMaxLifetime != nil {
		db.SetConnMaxLifetime(c.Database.ConnMaxLifetime.AsDuration())
	}

	// Create ent client with driver
	// Ent will automatically detect the dialect from the driver
	client := ent.NewClient(ent.Driver(drv))

	// Run auto migration
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Schema.Create(ctx, migrate.WithForeignKeys(false)); err != nil {
		helper.Errorf("failed creating schema resources: %v", err)
		return nil, nil, err
	}

	cleanup := func() {
		helper.Info("closing database connection")
		if err := client.Close(); err != nil {
			helper.Errorf("failed closing database connection: %v", err)
		}
	}

	helper.Info("database connection established")
	return client, cleanup, nil
}

// NewDB creates a raw database connection (for non-ent usage if needed)
func NewDB(c *conf.Data, logger log.Logger) (*sql.DB, func(), error) {
	helper := log.NewHelper(logger)

	db, err := sql.Open(c.Database.Driver, c.Database.Source)
	if err != nil {
		helper.Errorf("failed opening database connection: %v", err)
		return nil, nil, err
	}

	// Set connection pool settings
	if c.Database.MaxIdleConns > 0 {
		db.SetMaxIdleConns(int(c.Database.MaxIdleConns))
	}
	if c.Database.MaxOpenConns > 0 {
		db.SetMaxOpenConns(int(c.Database.MaxOpenConns))
	}
	if c.Database.ConnMaxLifetime != nil {
		db.SetConnMaxLifetime(c.Database.ConnMaxLifetime.AsDuration())
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		helper.Errorf("failed pinging database: %v", err)
		return nil, nil, err
	}

	cleanup := func() {
		helper.Info("closing database connection")
		if err := db.Close(); err != nil {
			helper.Errorf("failed closing database connection: %v", err)
		}
	}

	helper.Info("database connection established")
	return db, cleanup, nil
}

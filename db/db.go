package db

import (
	"database/sql"
	"embed"
	"io/ioutil"
	"os"

	"github.com/DATA-DOG/go-sqlmock"
	_ "github.com/lib/pq"
	migrate "github.com/rubenv/sql-migrate"
	"github.com/zephhyyrr/lat-echo/logger"
	"go.uber.org/zap"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func New(development bool) (*sql.DB, error) {
	uri := os.Getenv("DATABASE_URL")
	if uri == "" {
		uri = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
		logger.Warn("DATABASE_URL tidak ditemukan, menggunakan default localhost")
	}

	db, err := sql.Open("postgres", uri)
	if err != nil {
		return nil, err
	}

	// Migrasi database
	migrations := &migrate.EmbedFileSystemMigrationSource{
		FileSystem: migrationsFS,
		Root:       "migrations", // ini sesuai folder di dalam embed
	}

	if _, err := migrate.Exec(db, "postgres", migrations, migrate.Up); err != nil {
		return nil, err
	}

	// Seed database
	if development {
		seedFiles, err := ioutil.ReadDir("db/seed/")
		if err != nil {
			logger.Error("failed to read seed files", zap.Error(err))
		}

		for _, f := range seedFiles {
			c, err := ioutil.ReadFile("db/seed/" + f.Name())
			if err != nil {
				logger.Error("failed to read seed file", zap.Error(err))
			}

			if _, err = db.Exec(string(c)); err != nil {
				logger.Error("failed to seed database", zap.Error(err))
			}
		}
		logger.Info("seeded database")
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func Mock() (*sql.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		logger.Fatal("failed to create mock db", zap.Error(err))
	}
	return db, mock
}

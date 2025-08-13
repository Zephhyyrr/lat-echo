package stores

import (
	"database/sql"
)

type Stores struct {
	DB   *sql.DB
	Book BookStore
}

func New(db *sql.DB) *Stores {
	return &Stores{
		DB:   db,
		Book: &bookStore{db},
	}
}

func (s *Stores) Begin() (*sql.Tx, error) {
	return s.DB.Begin()
}

func (s *Stores) Commit(tx *sql.Tx) error {
	return tx.Commit()
}

func (s *Stores) Rollback(tx *sql.Tx) error {
	return tx.Rollback()
}

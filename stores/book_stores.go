package stores

import (
	"database/sql"

	"github.com/zephhyyrr/lat-echo/models"
)

type (
	BookStore interface {
		Get(tx *sql.Tx) ([]models.Book, error)
		Create(tx *sql.Tx, book models.Book) error
		Update(tx *sql.Tx, id int, book models.Book) error
		DeleteById(tx *sql.Tx, id int) error
	}

	bookStore struct {
		*sql.DB
	}
)

func (s *bookStore) Create(tx *sql.Tx, book models.Book) error {
	query := "INSERT INTO books (name) VALUES ($1)"
	var err error
	if tx != nil {
		_, err = tx.Exec(query, book.Name)
	} else {
		_, err = s.Exec(query, book.Name)
	}
	return err
}

func (s *bookStore) Update(tx *sql.Tx, id int, book models.Book) error {
	query := "UPDATE books SET name = $1 WHERE id = $2"
	var err error
	if tx != nil {
		_, err = tx.Exec(query, book.Name, id)
	} else {
		_, err = s.Exec(query, book.Name, id)
	}
	return err
}

func (s *bookStore) Get(tx *sql.Tx) ([]models.Book, error) {
	books := make([]models.Book, 0)

	query := "SELECT id, name from books"

	rows, err := s.Query(query)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var b models.Book
		err = rows.Scan(&b.ID, &b.Name)
		books = append(books, b)
	}

	return books, nil
}

func (s *bookStore) DeleteById(tx *sql.Tx, id int) error {
	query := "DELETE FROM books WHERE books.id = $1 RETURNING books.id"

	row, err := s.Exec(query, id)
	if err != nil {
		return err
	}

	if r, err := row.RowsAffected(); err != nil {
		return err
	} else if r == 0 {
		return sql.ErrNoRows
	}

	return nil
}

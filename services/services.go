package services

import (
	"database/sql"

	"github.com/zephhyyrr/lat-echo/models"
	"github.com/zephhyyrr/lat-echo/stores"
)

type Services struct {
	Book BookService
}

func New(s *stores.Stores) *Services {
	return &Services{
		Book: &bookService{stores: s},
	}
}

func (s *bookService) GetBookById(id int) (models.Book, error) {
	books, err := s.stores.Book.Get(nil)
	if err != nil {
		return models.Book{}, err
	}
	for _, b := range books {
		if b.ID == id {
			return b, nil
		}
	}
	return models.Book{}, sql.ErrNoRows
}

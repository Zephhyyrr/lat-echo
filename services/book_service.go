package services

import (
	"github.com/zephhyyrr/lat-echo/models"
	"github.com/zephhyyrr/lat-echo/stores"
)

type (
	BookService interface {
		GetBooks() ([]models.Book, error)
		GetBookById(id int) (models.Book, error)
		CreateBook(book models.Book) error
		UpdateBook(id int, book models.Book) error
		DeleteBookById(id int) error
	}

	bookService struct {
		stores *stores.Stores
	}
)

func (s *bookService) GetBooks() ([]models.Book, error) {
	r, err := s.stores.Book.Get(nil)
	return r, err
}

func (s *bookService) CreateBook(book models.Book) error {
	err := s.stores.Book.Create(nil, book)
	return err
}

func (s *bookService) UpdateBook(id int, book models.Book) error {
	err := s.stores.Book.Update(nil, id, book)
	return err
}

func (s *bookService) DeleteBookById(id int) error {
	err := s.stores.Book.DeleteById(nil, id)
	return err
}

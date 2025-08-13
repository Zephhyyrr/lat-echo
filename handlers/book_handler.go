package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/zephhyyrr/lat-echo/logger"
	"github.com/zephhyyrr/lat-echo/models"
	"github.com/zephhyyrr/lat-echo/services"
	"github.com/zephhyyrr/lat-echo/utils"
	"go.uber.org/zap"
)

type (
	BookHandler interface {
		CreateBook(c echo.Context) error
		UpdateBook(c echo.Context) error
		GetBooks(c echo.Context) error
		DeleteBook(c echo.Context) error
	}

	bookHandler struct {
		services.BookService
	}
)

// CreateBook
// @Summary Create a new book
// @Description Add a new book to the database
// @Tags Book
// @Accept json
// @Produce json
// @Param book body models.Book true "Book data"
// @Success 201 {object} models.Book
// @Failure 400 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /api/v1/book [post]
func (h *bookHandler) CreateBook(c echo.Context) error {
	var b models.Book

	if err := c.Bind(&b); err != nil {
		return c.JSON(http.StatusBadRequest, utils.Error{Message: "Invalid input"})
	}

	createdBook, err := h.BookService.CreateBook(&b)
	if err != nil {
		logger.Error("failed to create book", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, utils.Error{Message: err.Error()})
	}

	return c.JSON(http.StatusCreated, createdBook)
}

// UpdateBook
// @Summary Update a book by ID
// @Description Update book data in the database
// @Tags Book
// @Accept json
// @Produce json
// @Param id path int true "Book id"
// @Param book body models.Book true "Book data"
// @Success 200 {object} models.Book
// @Failure 400 {object} utils.Error
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /api/v1/book/{id} [put]
func (h *bookHandler) UpdateBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		logger.Error("failed to convert id", zap.Error(err))
		return c.JSON(http.StatusBadRequest, utils.Error{Message: "ID is invalid"})
	}

	var book models.Book
	if err := c.Bind(&book); err != nil {
		logger.Error("failed to bind request", zap.Error(err))
		return c.JSON(http.StatusBadRequest, utils.Error{Message: "Invalid request payload"})
	}

	// Pastikan ID dari URL digunakan
	book.ID = id

	// Update lewat service
	updatedBook := h.BookService.UpdateBook(id, book)

	return c.JSON(http.StatusOK, updatedBook)
}

// GetBooks
// @Summary Fetch a list of all books.
// @Description Fetch a list of all books.
// @Tags Book
// @Accept */*
// @Security Bearer Authentication
// @Param Authorization header string true "'Bearer _YOUR_TOKEN_'"
// @Produce json
// @Success 200 {object} []models.Book
// @Failure 500 {object} utils.Error
// @Router /api/v1/book [get]
func (h *bookHandler) GetBooks(c echo.Context) error {
	r, err := h.BookService.GetBooks()

	if err != nil {
		logger.Error("failed to get book", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, utils.Error{Message: err.Error()})
	}

	return c.JSON(http.StatusOK, r)
}

// DeleteBook
// @Summary Delete a book by ID.
// @Description Delete a book by ID.
// @Tags Book
// @Accept */*
// @Security Bearer Authentication
// @Produce json
// @Param id path int true "Book id"
// @Param Authorization header string true "'Bearer _YOUR_TOKEN_'"
// @Success 200 {integer} int "Deleted Book ID"
// @Failure 400 {object} utils.Error
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /api/v1/book/{id} [delete]
func (h *bookHandler) DeleteBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		logger.Error("failed to convert id", zap.Error(err))
		return c.JSON(http.StatusBadRequest, utils.Error{Message: "ID is Invalid"})
	}

	err = h.BookService.DeleteBookById(id)

	if err == sql.ErrNoRows {
		return c.JSON(http.StatusNotFound, utils.Error{Message: "not found"})
	} else if err != nil {
		logger.Error("failed to delete book", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, utils.Error{Message: err.Error()})
	}

	return c.JSON(http.StatusOK, "OK")
}

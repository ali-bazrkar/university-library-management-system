package service

import (
	"context"
	"strings"

	"library/internal/domain"
)

type BookService struct {
	books BookRepository
}

func NewBookService(books BookRepository) *BookService {
	return &BookService{books: books}
}

type BookInput struct {
	Title  string
	Author string
	ISBN   string
}

func (s *BookService) Add(ctx context.Context, in BookInput) (*domain.Book, error) {
	title := strings.TrimSpace(in.Title)
	author := strings.TrimSpace(in.Author)
	isbn := strings.TrimSpace(in.ISBN)
	if title == "" || author == "" || isbn == "" {
		return nil, domain.ErrValidation
	}
	book := &domain.Book{
		Title:       title,
		Author:      author,
		ISBN:        isbn,
		IsAvailable: true,
	}
	if err := s.books.Create(ctx, book); err != nil {
		return nil, err
	}
	return book, nil
}

func (s *BookService) Edit(ctx context.Context, id int64, in BookInput) (*domain.Book, error) {
	title := strings.TrimSpace(in.Title)
	author := strings.TrimSpace(in.Author)
	isbn := strings.TrimSpace(in.ISBN)
	if title == "" || author == "" || isbn == "" {
		return nil, domain.ErrValidation
	}
	book, err := s.books.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	book.Title = title
	book.Author = author
	book.ISBN = isbn
	if err := s.books.Update(ctx, book); err != nil {
		return nil, err
	}
	return book, nil
}

func (s *BookService) Delete(ctx context.Context, id int64) error {
	if _, err := s.books.GetByID(ctx, id); err != nil {
		return err
	}
	has, err := s.books.HasActiveLoan(ctx, id)
	if err != nil {
		return err
	}
	if has {
		return domain.ErrBookHasActiveLoan
	}
	return s.books.Delete(ctx, id)
}

func (s *BookService) Search(ctx context.Context, title string) ([]domain.Book, error) {
	return s.books.List(ctx, strings.TrimSpace(title))
}

func (s *BookService) Get(ctx context.Context, id int64) (*domain.Book, error) {
	return s.books.GetByID(ctx, id)
}

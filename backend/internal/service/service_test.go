package service_test

import (
	"context"
	"testing"
	"time"

	"library/internal/domain"
	"library/internal/service"
)

func TestRegisterDuplicateUsername(t *testing.T) {
	users := newMemUsers()
	auth := service.NewAuthService(users, plainHasher{}, plainTokens{})
	ctx := context.Background()
	if _, err := auth.Register(ctx, service.RegisterInput{Name: "a", Username: "u", Password: "p"}); err != nil {
		t.Fatal(err)
	}
	_, err := auth.Register(ctx, service.RegisterInput{Name: "b", Username: "u", Password: "p2"})
	if err != domain.ErrUsernameTaken {
		t.Fatalf("got %v", err)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	users := newMemUsers()
	auth := service.NewAuthService(users, plainHasher{}, plainTokens{})
	ctx := context.Background()
	if _, err := auth.Register(ctx, service.RegisterInput{Name: "a", Username: "u", Password: "secret"}); err != nil {
		t.Fatal(err)
	}
	_, err := auth.Login(ctx, service.LoginInput{Username: "u", Password: "wrong"})
	if err != domain.ErrInvalidCredentials {
		t.Fatalf("got %v", err)
	}
}

func TestBorrowAvailableAndUnavailable(t *testing.T) {
	loans := newMemLoans()
	books := newMemBooks(loans)
	uow := &memUOW{books: books, loans: loans}
	svc := service.NewLoanService(uow, loans, fixedClock{t: time.Now()})
	ctx := context.Background()
	b := &domain.Book{Title: "t", Author: "a", ISBN: "1", IsAvailable: true}
	if err := books.Create(ctx, b); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Borrow(ctx, 1, b.ID); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Borrow(ctx, 2, b.ID)
	if err != domain.ErrBookUnavailable {
		t.Fatalf("got %v", err)
	}
}

func TestReturnTwiceAndNonOwner(t *testing.T) {
	loans := newMemLoans()
	books := newMemBooks(loans)
	uow := &memUOW{books: books, loans: loans}
	svc := service.NewLoanService(uow, loans, fixedClock{t: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)})
	ctx := context.Background()
	b := &domain.Book{Title: "t", Author: "a", ISBN: "1", IsAvailable: true}
	if err := books.Create(ctx, b); err != nil {
		t.Fatal(err)
	}
	loan, err := svc.Borrow(ctx, 10, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Return(ctx, 99, loan.ID); err != domain.ErrForbidden {
		t.Fatalf("non-owner got %v", err)
	}
	if _, err := svc.Return(ctx, 10, loan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Return(ctx, 10, loan.ID); err != domain.ErrLoanAlreadyReturned {
		t.Fatalf("second return got %v", err)
	}
}

func TestDeleteBookWithActiveLoan(t *testing.T) {
	loans := newMemLoans()
	books := newMemBooks(loans)
	uow := &memUOW{books: books, loans: loans}
	loanSvc := service.NewLoanService(uow, loans, fixedClock{t: time.Now()})
	bookSvc := service.NewBookService(books)
	ctx := context.Background()
	b, err := bookSvc.Add(ctx, service.BookInput{Title: "t", Author: "a", ISBN: "isbn-1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := loanSvc.Borrow(ctx, 1, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := bookSvc.Delete(ctx, b.ID); err != domain.ErrBookHasActiveLoan {
		t.Fatalf("got %v", err)
	}
}

func TestDuplicateISBN(t *testing.T) {
	loans := newMemLoans()
	books := newMemBooks(loans)
	svc := service.NewBookService(books)
	ctx := context.Background()
	if _, err := svc.Add(ctx, service.BookInput{Title: "t", Author: "a", ISBN: "x"}); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Add(ctx, service.BookInput{Title: "t2", Author: "a2", ISBN: "x"})
	if err != domain.ErrISBNTaken {
		t.Fatalf("got %v", err)
	}
}

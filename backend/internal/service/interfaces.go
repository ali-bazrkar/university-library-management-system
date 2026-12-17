package service

import (
	"context"
	"time"

	"library/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	Count(ctx context.Context) (int64, error)
}

type BookRepository interface {
	Create(ctx context.Context, book *domain.Book) error
	GetByID(ctx context.Context, id int64) (*domain.Book, error)
	Update(ctx context.Context, book *domain.Book) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, title string) ([]domain.Book, error)
	HasActiveLoan(ctx context.Context, bookID int64) (bool, error)
}

type LoanRepository interface {
	Create(ctx context.Context, loan *domain.Loan) error
	GetByID(ctx context.Context, id int64) (*domain.Loan, error)
	Update(ctx context.Context, loan *domain.Loan) error
	ListAll(ctx context.Context) ([]domain.Loan, error)
	ListByMember(ctx context.Context, memberID int64) ([]domain.Loan, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenIssuer interface {
	Issue(userID int64, role domain.Role) (string, error)
	Parse(token string) (userID int64, role domain.Role, err error)
}

type Clock interface {
	Now() time.Time
}

type UnitOfWork interface {
	Do(ctx context.Context, fn func(books BookRepository, loans LoanRepository) error) error
}

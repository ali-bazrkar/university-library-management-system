package seed

import (
	"context"

	"library/internal/service"
)

type userCounter interface {
	Count(ctx context.Context) (int64, error)
}

func Run(ctx context.Context, users userCounter, auth *service.AuthService, books *service.BookService, loans *service.LoanService) error {
	_, _, _, _ = users, auth, books, loans
	return nil
}

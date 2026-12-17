package sqlite

import (
	"context"
	"database/sql"

	"library/internal/service"
)

type UnitOfWork struct {
	db *sql.DB
}

func NewUnitOfWork(db *sql.DB) *UnitOfWork {
	return &UnitOfWork{db: db}
}

func (u *UnitOfWork) Do(ctx context.Context, fn func(books service.BookRepository, loans service.LoanRepository) error) error {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	books := NewBookRepo(tx)
	loans := NewLoanRepo(tx)
	if err := fn(books, loans); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

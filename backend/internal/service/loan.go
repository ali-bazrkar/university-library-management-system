package service

import (
	"context"

	"library/internal/domain"
)

type LoanService struct {
	uow    UnitOfWork
	loans  LoanRepository
	clock  Clock
}

func NewLoanService(uow UnitOfWork, loans LoanRepository, clock Clock) *LoanService {
	return &LoanService{uow: uow, loans: loans, clock: clock}
}

func (s *LoanService) Borrow(ctx context.Context, memberID, bookID int64) (*domain.Loan, error) {
	var created *domain.Loan
	err := s.uow.Do(ctx, func(books BookRepository, loans LoanRepository) error {
		book, err := books.GetByID(ctx, bookID)
		if err != nil {
			return err
		}
		if !book.IsAvailable {
			return domain.ErrBookUnavailable
		}
		book.MarkBorrowed()
		if err := books.Update(ctx, book); err != nil {
			return err
		}
		loan := domain.NewLoan(bookID, memberID, s.clock.Now())
		if err := loans.Create(ctx, &loan); err != nil {
			return err
		}
		created = &loan
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *LoanService) Return(ctx context.Context, memberID, loanID int64) (*domain.Loan, error) {
	var updated *domain.Loan
	err := s.uow.Do(ctx, func(books BookRepository, loans LoanRepository) error {
		loan, err := loans.GetByID(ctx, loanID)
		if err != nil {
			return err
		}
		if loan.MemberID != memberID {
			return domain.ErrForbidden
		}
		if loan.IsReturned {
			return domain.ErrLoanAlreadyReturned
		}
		book, err := books.GetByID(ctx, loan.BookID)
		if err != nil {
			return err
		}
		now := s.clock.Now()
		loan.Close(now)
		if err := loans.Update(ctx, loan); err != nil {
			return err
		}
		book.MarkAvailable()
		if err := books.Update(ctx, book); err != nil {
			return err
		}
		updated = loan
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *LoanService) List(ctx context.Context, viewer *domain.User) ([]domain.Loan, error) {
	if viewer.IsAdmin() {
		return s.loans.ListAll(ctx)
	}
	return s.loans.ListByMember(ctx, viewer.ID)
}

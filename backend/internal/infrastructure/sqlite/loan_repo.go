package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"library/internal/domain"
)

type LoanRepo struct {
	db DBTX
}

func NewLoanRepo(db DBTX) *LoanRepo {
	return &LoanRepo{db: db}
}

const loanSelect = `SELECT l.id, l.book_id, l.member_id, l.borrow_date, l.return_date, l.is_returned,
	COALESCE(b.title, ''), COALESCE(u.name, '')
	FROM loans l
	LEFT JOIN books b ON b.id = l.book_id
	LEFT JOIN users u ON u.id = l.member_id`

func (r *LoanRepo) Create(ctx context.Context, loan *domain.Loan) error {
	ret := 0
	if loan.IsReturned {
		ret = 1
	}
	var returnDate any
	if loan.ReturnDate != nil {
		returnDate = loan.ReturnDate.UTC().Format(time.RFC3339)
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO loans (book_id, member_id, borrow_date, return_date, is_returned) VALUES (?, ?, ?, ?, ?)`,
		loan.BookID, loan.MemberID, loan.BorrowDate.UTC().Format(time.RFC3339), returnDate, ret,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	loan.ID = id
	return nil
}

func (r *LoanRepo) GetByID(ctx context.Context, id int64) (*domain.Loan, error) {
	row := r.db.QueryRowContext(ctx, loanSelect+` WHERE l.id = ?`, id)
	return scanLoan(row)
}

func (r *LoanRepo) Update(ctx context.Context, loan *domain.Loan) error {
	ret := 0
	if loan.IsReturned {
		ret = 1
	}
	var returnDate any
	if loan.ReturnDate != nil {
		returnDate = loan.ReturnDate.UTC().Format(time.RFC3339)
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE loans SET book_id = ?, member_id = ?, borrow_date = ?, return_date = ?, is_returned = ? WHERE id = ?`,
		loan.BookID, loan.MemberID, loan.BorrowDate.UTC().Format(time.RFC3339), returnDate, ret, loan.ID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *LoanRepo) ListAll(ctx context.Context) ([]domain.Loan, error) {
	rows, err := r.db.QueryContext(ctx, loanSelect+` ORDER BY l.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLoans(rows)
}

func (r *LoanRepo) ListByMember(ctx context.Context, memberID int64) ([]domain.Loan, error) {
	rows, err := r.db.QueryContext(ctx, loanSelect+` WHERE l.member_id = ? ORDER BY l.id DESC`, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLoans(rows)
}

func scanLoan(row *sql.Row) (*domain.Loan, error) {
	var l domain.Loan
	var borrow, retDate sql.NullString
	var returned int
	err := row.Scan(&l.ID, &l.BookID, &l.MemberID, &borrow, &retDate, &returned, &l.BookTitle, &l.MemberName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := fillLoanTimes(&l, borrow, retDate, returned); err != nil {
		return nil, err
	}
	return &l, nil
}

func scanLoans(rows *sql.Rows) ([]domain.Loan, error) {
	var out []domain.Loan
	for rows.Next() {
		var l domain.Loan
		var borrow, retDate sql.NullString
		var returned int
		if err := rows.Scan(&l.ID, &l.BookID, &l.MemberID, &borrow, &retDate, &returned, &l.BookTitle, &l.MemberName); err != nil {
			return nil, err
		}
		if err := fillLoanTimes(&l, borrow, retDate, returned); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func fillLoanTimes(l *domain.Loan, borrow, retDate sql.NullString, returned int) error {
	t, err := time.Parse(time.RFC3339, borrow.String)
	if err != nil {
		return err
	}
	l.BorrowDate = t
	if retDate.Valid && retDate.String != "" {
		rt, err := time.Parse(time.RFC3339, retDate.String)
		if err != nil {
			return err
		}
		l.ReturnDate = &rt
	}
	l.IsReturned = returned == 1
	return nil
}

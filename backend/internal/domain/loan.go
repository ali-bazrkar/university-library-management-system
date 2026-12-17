package domain

import "time"

type Loan struct {
	ID         int64
	BookID     int64
	MemberID   int64
	BorrowDate time.Time
	ReturnDate *time.Time
	IsReturned bool
	BookTitle  string
	MemberName string
}

func NewLoan(bookID, memberID int64, now time.Time) Loan {
	return Loan{
		BookID:     bookID,
		MemberID:   memberID,
		BorrowDate: now,
		IsReturned: false,
	}
}

func (l *Loan) Close(now time.Time) {
	l.ReturnDate = &now
	l.IsReturned = true
}

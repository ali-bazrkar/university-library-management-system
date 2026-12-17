package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"library/internal/domain"
)

type BookRepo struct {
	db DBTX
}

type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func NewBookRepo(db DBTX) *BookRepo {
	return &BookRepo{db: db}
}

func (r *BookRepo) Create(ctx context.Context, book *domain.Book) error {
	avail := 0
	if book.IsAvailable {
		avail = 1
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO books (title, author, isbn, is_available) VALUES (?, ?, ?, ?)`,
		book.Title, book.Author, book.ISBN, avail,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrISBNTaken
		}
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	book.ID = id
	return nil
}

func (r *BookRepo) GetByID(ctx context.Context, id int64) (*domain.Book, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, title, author, isbn, is_available FROM books WHERE id = ?`, id)
	return scanBook(row)
}

func (r *BookRepo) Update(ctx context.Context, book *domain.Book) error {
	avail := 0
	if book.IsAvailable {
		avail = 1
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE books SET title = ?, author = ?, isbn = ?, is_available = ? WHERE id = ?`,
		book.Title, book.Author, book.ISBN, avail, book.ID,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrISBNTaken
		}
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

func (r *BookRepo) Delete(ctx context.Context, id int64) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM loans WHERE book_id = ? AND is_returned = 1`, id); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `DELETE FROM books WHERE id = ?`, id)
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

func (r *BookRepo) List(ctx context.Context, title string) ([]domain.Book, error) {
	var rows *sql.Rows
	var err error
	if title == "" {
		rows, err = r.db.QueryContext(ctx,
			`SELECT id, title, author, isbn, is_available FROM books ORDER BY id`)
	} else {
		rows, err = r.db.QueryContext(ctx,
			`SELECT id, title, author, isbn, is_available FROM books
			 WHERE lower(title) LIKE '%' || lower(?) || '%' ORDER BY id`, title)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Book
	for rows.Next() {
		b, err := scanBookRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

func (r *BookRepo) HasActiveLoan(ctx context.Context, bookID int64) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM loans WHERE book_id = ? AND is_returned = 0`, bookID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func scanBook(row *sql.Row) (*domain.Book, error) {
	var b domain.Book
	var avail int
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &avail)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	b.IsAvailable = avail == 1
	return &b, nil
}

func scanBookRows(rows *sql.Rows) (*domain.Book, error) {
	var b domain.Book
	var avail int
	if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &avail); err != nil {
		return nil, err
	}
	b.IsAvailable = avail == 1
	return &b, nil
}

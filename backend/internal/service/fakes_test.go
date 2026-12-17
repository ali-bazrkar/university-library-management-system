package service_test

import (
	"context"
	"sync"
	"time"

	"library/internal/domain"
	"library/internal/service"
)

type memUsers struct {
	mu    sync.Mutex
	byID  map[int64]*domain.User
	byUser map[string]*domain.User
	seq   int64
}

func newMemUsers() *memUsers {
	return &memUsers{byID: map[int64]*domain.User{}, byUser: map[string]*domain.User{}}
}

func (m *memUsers) Create(_ context.Context, user *domain.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byUser[user.Username]; ok {
		return domain.ErrUsernameTaken
	}
	m.seq++
	cp := *user
	cp.ID = m.seq
	m.byID[cp.ID] = &cp
	m.byUser[cp.Username] = &cp
	user.ID = cp.ID
	return nil
}

func (m *memUsers) GetByID(_ context.Context, id int64) (*domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *memUsers) GetByUsername(_ context.Context, username string) (*domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.byUser[username]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *memUsers) Count(_ context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.byID)), nil
}

type memBooks struct {
	mu   sync.Mutex
	byID map[int64]*domain.Book
	isbn map[string]int64
	seq  int64
	loans *memLoans
}

func newMemBooks(loans *memLoans) *memBooks {
	return &memBooks{byID: map[int64]*domain.Book{}, isbn: map[string]int64{}, loans: loans}
}

func (m *memBooks) Create(_ context.Context, book *domain.Book) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.isbn[book.ISBN]; ok {
		return domain.ErrISBNTaken
	}
	m.seq++
	cp := *book
	cp.ID = m.seq
	m.byID[cp.ID] = &cp
	m.isbn[cp.ISBN] = cp.ID
	book.ID = cp.ID
	return nil
}

func (m *memBooks) GetByID(_ context.Context, id int64) (*domain.Book, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *b
	return &cp, nil
}

func (m *memBooks) Update(_ context.Context, book *domain.Book) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.byID[book.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if other, ok := m.isbn[book.ISBN]; ok && other != book.ID {
		return domain.ErrISBNTaken
	}
	delete(m.isbn, old.ISBN)
	cp := *book
	m.byID[book.ID] = &cp
	m.isbn[book.ISBN] = book.ID
	return nil
}

func (m *memBooks) Delete(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.byID[id]
	if !ok {
		return domain.ErrNotFound
	}
	delete(m.isbn, b.ISBN)
	delete(m.byID, id)
	return nil
}

func (m *memBooks) List(_ context.Context, title string) ([]domain.Book, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Book
	for _, b := range m.byID {
		out = append(out, *b)
	}
	return out, nil
}

func (m *memBooks) HasActiveLoan(_ context.Context, bookID int64) (bool, error) {
	return m.loans.hasActive(bookID), nil
}

type memLoans struct {
	mu   sync.Mutex
	byID map[int64]*domain.Loan
	seq  int64
}

func newMemLoans() *memLoans {
	return &memLoans{byID: map[int64]*domain.Loan{}}
}

func (m *memLoans) hasActive(bookID int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.byID {
		if l.BookID == bookID && !l.IsReturned {
			return true
		}
	}
	return false
}

func (m *memLoans) Create(_ context.Context, loan *domain.Loan) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	cp := *loan
	cp.ID = m.seq
	m.byID[cp.ID] = &cp
	loan.ID = cp.ID
	return nil
}

func (m *memLoans) GetByID(_ context.Context, id int64) (*domain.Loan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *l
	return &cp, nil
}

func (m *memLoans) Update(_ context.Context, loan *domain.Loan) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byID[loan.ID]; !ok {
		return domain.ErrNotFound
	}
	cp := *loan
	m.byID[loan.ID] = &cp
	return nil
}

func (m *memLoans) ListAll(_ context.Context) ([]domain.Loan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Loan
	for _, l := range m.byID {
		out = append(out, *l)
	}
	return out, nil
}

func (m *memLoans) ListByMember(_ context.Context, memberID int64) ([]domain.Loan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Loan
	for _, l := range m.byID {
		if l.MemberID == memberID {
			out = append(out, *l)
		}
	}
	return out, nil
}

type memUOW struct {
	books *memBooks
	loans *memLoans
}

func (u *memUOW) Do(ctx context.Context, fn func(books service.BookRepository, loans service.LoanRepository) error) error {
	return fn(u.books, u.loans)
}

type plainHasher struct{}

func (plainHasher) Hash(password string) (string, error) { return "h:" + password, nil }
func (plainHasher) Compare(hash, password string) error {
	if hash != "h:"+password {
		return domain.ErrInvalidCredentials
	}
	return nil
}

type plainTokens struct{}

func (plainTokens) Issue(userID int64, role domain.Role) (string, error) {
	return "t", nil
}
func (plainTokens) Parse(token string) (int64, domain.Role, error) {
	return 0, "", domain.ErrInvalidCredentials
}

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"library/internal/domain"
	"library/internal/service"
)

type Server struct {
	auth  *service.AuthService
	books *service.BookService
	loans *service.LoanService
}

func NewServer(auth *service.AuthService, books *service.BookService, loans *service.LoanService) *Server {
	return &Server{auth: auth, books: books, loans: loans}
}

type userDTO struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type bookDTO struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	ISBN        string `json:"isbn"`
	IsAvailable bool   `json:"isAvailable"`
}

type loanDTO struct {
	ID         int64   `json:"id"`
	BookID     int64   `json:"bookId"`
	MemberID   int64   `json:"memberId"`
	BorrowDate string  `json:"borrowDate"`
	ReturnDate *string `json:"returnDate"`
	IsReturned bool    `json:"isReturned"`
	BookTitle  string  `json:"bookTitle"`
	MemberName string  `json:"memberName"`
}

func toUserDTO(u *domain.User) userDTO {
	return userDTO{ID: u.ID, Name: u.Name, Username: u.Username, Role: string(u.Role)}
}

func toBookDTO(b *domain.Book) bookDTO {
	return bookDTO{ID: b.ID, Title: b.Title, Author: b.Author, ISBN: b.ISBN, IsAvailable: b.IsAvailable}
}

func toLoanDTO(l *domain.Loan) loanDTO {
	dto := loanDTO{
		ID: l.ID, BookID: l.BookID, MemberID: l.MemberID,
		BorrowDate: l.BorrowDate.UTC().Format(time.RFC3339),
		IsReturned: l.IsReturned, BookTitle: l.BookTitle, MemberName: l.MemberName,
	}
	if l.ReturnDate != nil {
		s := l.ReturnDate.UTC().Format(time.RFC3339)
		dto.ReturnDate = &s
	}
	return dto
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است")
		return
	}
	user, err := s.auth.Register(r.Context(), service.RegisterInput{
		Name: body.Name, Username: body.Username, Password: body.Password,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toUserDTO(user))
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است")
		return
	}
	res, err := s.auth.Login(r.Context(), service.LoginInput{
		Username: body.Username, Password: body.Password,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": res.Token,
		"user":  toUserDTO(&res.User),
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	user, err := s.auth.Me(r.Context(), u.ID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(user))
}

func (s *Server) handleListBooks(w http.ResponseWriter, r *http.Request) {
	books, err := s.books.Search(r.Context(), r.URL.Query().Get("title"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	out := make([]bookDTO, 0, len(books))
	for i := range books {
		out = append(out, toBookDTO(&books[i]))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateBook(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title  string `json:"title"`
		Author string `json:"author"`
		ISBN   string `json:"isbn"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است")
		return
	}
	book, err := s.books.Add(r.Context(), service.BookInput{
		Title: body.Title, Author: body.Author, ISBN: body.ISBN,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBookDTO(book))
}

func (s *Server) handleUpdateBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است")
		return
	}
	var body struct {
		Title  string `json:"title"`
		Author string `json:"author"`
		ISBN   string `json:"isbn"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است")
		return
	}
	book, err := s.books.Edit(r.Context(), id, service.BookInput{
		Title: body.Title, Author: body.Author, ISBN: body.ISBN,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toBookDTO(book))
}

func (s *Server) handleDeleteBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است")
		return
	}
	if err := s.books.Delete(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCreateLoan(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	var body struct {
		BookID int64 `json:"bookId"`
	}
	if err := decodeJSON(r, &body); err != nil || body.BookID == 0 {
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است")
		return
	}
	loan, err := s.loans.Borrow(r.Context(), u.ID, body.BookID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toLoanDTO(loan))
}

func (s *Server) handleReturnLoan(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است")
		return
	}
	loan, err := s.loans.Return(r.Context(), u.ID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toLoanDTO(loan))
}

func (s *Server) handleListLoans(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	viewer := &domain.User{ID: u.ID, Role: u.Role}
	loans, err := s.loans.List(r.Context(), viewer)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	out := make([]loanDTO, 0, len(loans))
	for i := range loans {
		out = append(out, toLoanDTO(&loans[i]))
	}
	writeJSON(w, http.StatusOK, out)
}

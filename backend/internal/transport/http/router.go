package httpapi

import (
	"io/fs"
	"net/http"

	"library/internal/domain"
	"library/internal/service"
)

func NewRouter(s *Server, tokens service.TokenIssuer, staticFS fs.FS, devCORS bool) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("POST /api/register", http.HandlerFunc(s.handleRegister))
	mux.Handle("POST /api/login", http.HandlerFunc(s.handleLogin))

	mux.Handle("GET /api/me", authMiddleware(tokens, http.HandlerFunc(s.handleMe)))
	mux.Handle("GET /api/books", authMiddleware(tokens, http.HandlerFunc(s.handleListBooks)))
	mux.Handle("POST /api/books", authMiddleware(tokens, requireRole(domain.RoleAdmin)(http.HandlerFunc(s.handleCreateBook))))
	mux.Handle("PUT /api/books/{id}", authMiddleware(tokens, requireRole(domain.RoleAdmin)(http.HandlerFunc(s.handleUpdateBook))))
	mux.Handle("DELETE /api/books/{id}", authMiddleware(tokens, requireRole(domain.RoleAdmin)(http.HandlerFunc(s.handleDeleteBook))))
	mux.Handle("POST /api/loans", authMiddleware(tokens, requireRole(domain.RoleMember)(http.HandlerFunc(s.handleCreateLoan))))
	mux.Handle("PUT /api/loans/{id}/return", authMiddleware(tokens, requireRole(domain.RoleMember)(http.HandlerFunc(s.handleReturnLoan))))
	mux.Handle("GET /api/loans", authMiddleware(tokens, http.HandlerFunc(s.handleListLoans)))

	mux.Handle("/", StaticHandler(staticFS))

	var h http.Handler = mux
	h = corsMiddleware(devCORS, h)
	h = loggingMiddleware(h)
	h = recoverMiddleware(h)
	return h
}

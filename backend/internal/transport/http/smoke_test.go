package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"testing/fstest"

	"library/internal/infrastructure/security"
	"library/internal/infrastructure/sqlite"
	"library/internal/infrastructure/system"
	"library/internal/service"
	httpapi "library/internal/transport/http"
)

func TestHTTPSmoke(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(); _ = os.Remove(dbPath) })

	users := sqlite.NewUserRepo(db)
	books := sqlite.NewBookRepo(db)
	loans := sqlite.NewLoanRepo(db)
	uow := sqlite.NewUnitOfWork(db)
	hasher := security.NewBcryptHasher()
	tokens := security.NewHMACTokenIssuer("test-secret")
	clock := system.NewClock()
	authSvc := service.NewAuthService(users, hasher, tokens)
	bookSvc := service.NewBookService(books)
	loanSvc := service.NewLoanService(uow, loans, clock)
	srv := httpapi.NewServer(authSvc, bookSvc, loanSvc)
	var empty fs.FS = fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("ok")}}
	handler := httpapi.NewRouter(srv, tokens, empty, false)

	// create admin via service (no public admin register)
	if _, err := authSvc.CreateAdmin(context.Background(), service.RegisterInput{
		Name: "Admin", Username: "admin", Password: "admin123",
	}); err != nil {
		t.Fatal(err)
	}

	adminToken := mustLogin(t, handler, "admin", "admin123")
	bookID := mustCreateBook(t, handler, adminToken, map[string]string{
		"title": "Test Book", "author": "Author", "isbn": "ISBN-SMOKE-1",
	})

	mustRegister(t, handler, "member1", "pass123")
	memberToken := mustLogin(t, handler, "member1", "pass123")
	loanID := mustBorrow(t, handler, memberToken, bookID)
	mustReturn(t, handler, memberToken, loanID)
	mustDeleteBook(t, handler, adminToken, bookID)
}

func mustLogin(t *testing.T, h http.Handler, user, pass string) string {
	t.Helper()
	body := map[string]string{"username": user, "password": pass}
	res := doJSON(t, h, http.MethodPost, "/api/login", "", body)
	if res.StatusCode != 200 {
		t.Fatalf("login status %d body %s", res.StatusCode, res.Body)
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal([]byte(res.Body), &out); err != nil || out.Token == "" {
		t.Fatalf("login parse: %v %s", err, res.Body)
	}
	return out.Token
}

func mustRegister(t *testing.T, h http.Handler, user, pass string) {
	t.Helper()
	body := map[string]string{"name": "Member", "username": user, "password": pass}
	res := doJSON(t, h, http.MethodPost, "/api/register", "", body)
	if res.StatusCode != 201 {
		t.Fatalf("register status %d body %s", res.StatusCode, res.Body)
	}
}

func mustCreateBook(t *testing.T, h http.Handler, token string, body map[string]string) int64 {
	t.Helper()
	res := doJSON(t, h, http.MethodPost, "/api/books", token, body)
	if res.StatusCode != 201 {
		t.Fatalf("create book status %d body %s", res.StatusCode, res.Body)
	}
	var out struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(res.Body), &out)
	return out.ID
}

func mustBorrow(t *testing.T, h http.Handler, token string, bookID int64) int64 {
	t.Helper()
	res := doJSON(t, h, http.MethodPost, "/api/loans", token, map[string]any{"bookId": bookID})
	if res.StatusCode != 201 {
		t.Fatalf("borrow status %d body %s", res.StatusCode, res.Body)
	}
	var out struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(res.Body), &out)
	return out.ID
}

func mustReturn(t *testing.T, h http.Handler, token string, loanID int64) {
	t.Helper()
	res := doJSON(t, h, http.MethodPut, "/api/loans/"+itoa(loanID)+"/return", token, nil)
	if res.StatusCode != 200 {
		t.Fatalf("return status %d body %s", res.StatusCode, res.Body)
	}
}

func mustDeleteBook(t *testing.T, h http.Handler, token string, bookID int64) {
	t.Helper()
	res := doJSON(t, h, http.MethodDelete, "/api/books/"+itoa(bookID), token, nil)
	if res.StatusCode != 204 {
		t.Fatalf("delete status %d body %s", res.StatusCode, res.Body)
	}
}

type jsonRes struct {
	StatusCode int
	Body       string
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, body any) jsonRes {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return jsonRes{StatusCode: rr.Code, Body: rr.Body.String()}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

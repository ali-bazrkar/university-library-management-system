package seed

import (
	"context"
	"fmt"
	"log"

	"library/internal/service"
)

type userCounter interface {
	Count(ctx context.Context) (int64, error)
}

func Run(ctx context.Context, users userCounter, auth *service.AuthService, books *service.BookService, loans *service.LoanService) error {
	n, err := users.Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	log.Println("seeding database…")

	if _, err := auth.CreateAdmin(ctx, service.RegisterInput{
		Name: "مدیر کتابخانه", Username: "admin", Password: "admin123",
	}); err != nil {
		return fmt.Errorf("admin: %w", err)
	}

	member, err := auth.Register(ctx, service.RegisterInput{
		Name: "علی بذرکار", Username: "ali", Password: "member123",
	})
	if err != nil {
		return fmt.Errorf("member: %w", err)
	}

	catalog := []service.BookInput{
		{Title: "شاهنامه", Author: "فردوسی", ISBN: "978-600-0001"},
		{Title: "گلستان", Author: "سعدی", ISBN: "978-600-0002"},
		{Title: "بوف کور", Author: "صادق هدایت", ISBN: "978-600-0003"},
		{Title: "کلیدر", Author: "محمود دولت‌آبادی", ISBN: "978-600-0004"},
		{Title: "سووشون", Author: "سیمین دانشور", ISBN: "978-600-0005"},
		{Title: "مثنوی معنوی", Author: "مولوی", ISBN: "978-600-0006"},
		{Title: "دیوان حافظ", Author: "حافظ", ISBN: "978-600-0007"},
		{Title: "Clean Code", Author: "Robert C. Martin", ISBN: "978-013-2350"},
		{Title: "Design Patterns", Author: "GoF", ISBN: "978-020-1633"},
		{Title: "مهندسی نرم‌افزار", Author: "Sommerville", ISBN: "978-013-3943"},
		{Title: "The Go Programming Language", Author: "Donovan & Kernighan", ISBN: "978-013-4190"},
		{Title: "The Pragmatic Programmer", Author: "Hunt & Thomas", ISBN: "978-013-5957"},
	}

	var firstBookID int64
	for i, in := range catalog {
		b, err := books.Add(ctx, in)
		if err != nil {
			return fmt.Errorf("book %s: %w", in.Title, err)
		}
		if i == 0 {
			firstBookID = b.ID
		}
	}

	if _, err := loans.Borrow(ctx, member.ID, firstBookID); err != nil {
		return fmt.Errorf("loan: %w", err)
	}

	log.Println("seed complete")
	return nil
}

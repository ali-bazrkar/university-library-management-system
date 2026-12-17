package domain

type Book struct {
	ID          int64
	Title       string
	Author      string
	ISBN        string
	IsAvailable bool
}

func (b *Book) MarkBorrowed() {
	b.IsAvailable = false
}

func (b *Book) MarkAvailable() {
	b.IsAvailable = true
}

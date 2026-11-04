package domain

import "time"

type User struct {
	ID       int64
	Username string
	Password string
}

type Book struct {
	ID        int64
	Type      string
	ISBN      *string
	Title     string
	Published *time.Time
	SeriesID  *int64
	SeriesPos *int
}

type TextBook struct {
	ID         int64
	EBook      bool
	TotalPages int
}

type AudioBook struct {
	ID       int64
	Narrator *string
	Duration int64
}

type Author struct {
	ID   int64
	Name string
}

type BookAuthor struct {
	AuthorID int64
	BookID   int64
}

type Series struct {
	ID   int64
	Name string
}

type ReadingStatus struct {
	ID   int64
	Name string
}

const (
	StatusWantToRead int64 = 1
	StatusReading    int64 = 2
	StatusRead       int64 = 3
	StatusAbandoned  int64 = 4
)

type ShelfItem struct {
	ID         int64
	UserID     int64
	BookID     int64
	StatusID   int64
	StartDate  *time.Time
	FinishDate *time.Time
}

type ReadingLog struct {
	ID      int64
	UserID  int64
	BookID  int64
	Date    time.Time
	Page    *int
	Second  *int64
	Comment *string
}

type Review struct {
	ID     int64
	BookID int64
	UserID int64
	Rating int
	Text   string
}

type AcquisitionType struct {
	ID   int64
	Name string
}

type Currency struct {
	ID   int64
	Name string
}

type BookOwnership struct {
	ID                int64
	UserID            int64
	BookID            int64
	Acquired          time.Time
	AcquisitionTypeID int64
	PriceCents        *int64
	CurrencyID        *int64
	ReturnDate        *time.Time
}

package domain

import "errors"

var (
	ErrNegativePageValue  = errors.New("page value must not be negative")
	ErrPageExceedsTotal   = errors.New("page value exceeds total pages")
	ErrFinishedBookUpdate = errors.New("cannot update progress of a finished book")
)

func (s *ShelfItem) UpdateTextProgress(book TextBook, page int) (*ReadingLog, error) {
	if page < 0 {
		return nil, ErrNegativePageValue
	}
	if page > book.TotalPages {
		return nil, ErrPageExceedsTotal
	}
	if s.StatusID == StatusRead || s.StatusID == StatusAbandoned {
		return nil, ErrFinishedBookUpdate
	}
	return nil, nil
}

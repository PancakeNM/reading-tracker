package domain

import "errors"

var ErrNegativePageValue = errors.New("page value must not be negative")

func (s *ShelfItem) UpdateTextProgress(book TextBook, page int) (*ReadingLog, error) {
	return nil, nil
}

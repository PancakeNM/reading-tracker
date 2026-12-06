package domain

import "errors"

var ErrInvalidRating = errors.New("rating must be from 1 to 5")

func NewReview(userID, bookID int64, rating int, text string) (*Review, error) {
	return nil, nil
}

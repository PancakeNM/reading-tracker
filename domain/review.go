package domain

import "errors"

var ErrInvalidRating = errors.New("rating must be from 1 to 5")

func NewReview(userID, bookID int64, rating int, text string) (*Review, error) {
	if rating < 1 || rating > 5 {
		return nil, ErrInvalidRating
	}
	return &Review{
		UserID: userID,
		BookID: bookID,
		Rating: rating,
		Text:   text,
	}, nil
}

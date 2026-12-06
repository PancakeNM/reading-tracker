package domain

import (
	"errors"
	"testing"
)

func TestNewReviewErrors(t *testing.T) {
	tests := []struct {
		name    string
		userID  int64
		bookID  int64
		rating  int
		text    string
		wantErr error
	}{
		{
			name:    "rating below range",
			userID:  1,
			bookID:  2,
			rating:  0,
			text:    "хорошая книга",
			wantErr: ErrInvalidRating,
		},
		{
			name:    "rating above range",
			userID:  1,
			bookID:  2,
			rating:  6,
			text:    "хорошая книга",
			wantErr: ErrInvalidRating,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewReview(tt.userID, tt.bookID, tt.rating, tt.text)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("NewReview(rating=%d) error = %v, want %v", tt.rating, err, tt.wantErr)
			}
		})
	}
}

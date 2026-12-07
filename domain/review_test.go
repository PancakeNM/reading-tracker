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

func TestNewReview(t *testing.T) {
	tests := []struct {
		name     string
		userID   int64
		bookID   int64
		rating   int
		text     string
		wantText string
	}{
		{
			name:     "regular review",
			userID:   1,
			bookID:   2,
			rating:   4,
			text:     "хорошая книга",
			wantText: "хорошая книга",
		},
		{
			name:     "blank text",
			userID:   1,
			bookID:   2,
			rating:   4,
			text:     "   ",
			wantText: "",
		},
		{
			name:     "empty text",
			userID:   1,
			bookID:   2,
			rating:   4,
			text:     "",
			wantText: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			review, err := NewReview(tt.userID, tt.bookID, tt.rating, tt.text)
			if err != nil {
				t.Fatalf("NewReview() error = %v, want nil", err)
			}
			if review == nil {
				t.Fatalf("NewReview() returned nil review, want a review")
			}
			if review.UserID != tt.userID || review.BookID != tt.bookID {
				t.Errorf("review UserID/BookID = %d/%d, want %d/%d", review.UserID, review.BookID, tt.userID, tt.bookID)
			}
			if review.Rating != tt.rating {
				t.Errorf("review Rating = %d, want %d", review.Rating, tt.rating)
			}
			if review.Text != tt.wantText {
				t.Errorf("review Text = %q, want %q", review.Text, tt.wantText)
			}
		})
	}
}

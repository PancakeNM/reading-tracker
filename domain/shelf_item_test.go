package domain

import (
	"errors"
	"testing"
)

func TestUpdateTextProgressErrors(t *testing.T) {
	tests := []struct {
		name    string
		item    ShelfItem
		book    TextBook
		page    int
		wantErr error
	}{
		{
			name:    "negative page",
			item:    ShelfItem{},
			book:    TextBook{TotalPages: 100},
			page:    -1,
			wantErr: ErrNegativePageValue,
		},
		{
			name:    "page exceeds total",
			item:    ShelfItem{},
			book:    TextBook{TotalPages: 100},
			page:    101,
			wantErr: ErrPageExceedsTotal,
		},
		{
			name:    "book is read",
			item:    ShelfItem{StatusID: StatusRead},
			book:    TextBook{TotalPages: 100},
			page:    50,
			wantErr: ErrFinishedBookUpdate,
		},
		{
			name:    "book is abandoned",
			item:    ShelfItem{StatusID: StatusAbandoned},
			book:    TextBook{TotalPages: 100},
			page:    50,
			wantErr: ErrFinishedBookUpdate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.item.UpdateTextProgress(tt.book, tt.page)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("UpdateTextProgress(page=%d) error = %v, want %v", tt.page, err, tt.wantErr)
			}
		})
	}
}

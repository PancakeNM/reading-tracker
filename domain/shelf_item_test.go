package domain

import (
	"errors"
	"testing"
	"time"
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

func TestUpdateAudioProgressErrors(t *testing.T) {
	tests := []struct {
		name    string
		item    ShelfItem
		book    AudioBook
		second  int64
		wantErr error
	}{
		{
			name:    "negative time",
			item:    ShelfItem{},
			book:    AudioBook{Duration: 100},
			second:  -1,
			wantErr: ErrNegativeTimeValue,
		},
		{
			name:    "time exceeds total",
			item:    ShelfItem{},
			book:    AudioBook{Duration: 100},
			second:  101,
			wantErr: ErrTimeExceedsTotal,
		},
		{
			name:    "book is read",
			item:    ShelfItem{StatusID: StatusRead},
			book:    AudioBook{Duration: 100},
			second:  50,
			wantErr: ErrFinishedBookUpdate,
		},
		{
			name:    "book is abandoned",
			item:    ShelfItem{StatusID: StatusAbandoned},
			book:    AudioBook{Duration: 100},
			second:  50,
			wantErr: ErrFinishedBookUpdate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.item.UpdateAudioProgress(tt.book, tt.second)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("UpdateAudioProgress(second=%d) error = %v, want %v", tt.second, err, tt.wantErr)
			}
		})
	}
}

func TestUpdateAudioProgress(t *testing.T) {
	tests := []struct {
		name    string
		item    ShelfItem
		book    AudioBook
		second  int64
		wantLog *ReadingLog
	}{
		{
			name:    "regular second",
			item:    ShelfItem{UserID: 1, BookID: 2, StatusID: StatusReading},
			book:    AudioBook{Duration: 100},
			second:  50,
			wantLog: &ReadingLog{UserID: 1, BookID: 2, Second: new(int64(50))},
		},
		{
			name:    "zero second",
			item:    ShelfItem{UserID: 1, BookID: 2, StatusID: StatusReading},
			book:    AudioBook{Duration: 100},
			second:  0,
			wantLog: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := tt.item.UpdateAudioProgress(tt.book, tt.second)
			if err != nil {
				t.Fatalf("UpdateAudioProgress(second=%d) error = %v, want nil", tt.second, err)
			}
			if tt.wantLog == nil {
				if log != nil {
					t.Errorf("UpdateAudioProgress(second=%d) returned a log, want nil", tt.second)
				}
				return
			}
			if log == nil {
				t.Fatalf("UpdateAudioProgress(second=%d) returned nil log, want a log", tt.second)
			}
			if log.UserID != tt.wantLog.UserID || log.BookID != tt.wantLog.BookID {
				t.Errorf("log UserID/BookID = %d/%d, want %d/%d", log.UserID, log.BookID, tt.wantLog.UserID, tt.wantLog.BookID)
			}
			if log.Second == nil {
				t.Errorf("log Second = nil, want %d", *tt.wantLog.Second)
			} else if *log.Second != *tt.wantLog.Second {
				t.Errorf("log Second = %d, want %d", *log.Second, *tt.wantLog.Second)
			}
			if log.Date.IsZero() {
				t.Errorf("log Date is not set")
			}
		})
	}
}

func TestUpdateAudioProgressFinishes(t *testing.T) {
	tests := []struct {
		name   string
		item   ShelfItem
		book   AudioBook
		second int64
	}{
		{
			name:   "last second",
			item:   ShelfItem{UserID: 1, BookID: 2, StatusID: StatusReading},
			book:   AudioBook{Duration: 100},
			second: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := tt.item.UpdateAudioProgress(tt.book, tt.second)
			if err != nil {
				t.Fatalf("UpdateAudioProgress(second=%d) error = %v, want nil", tt.second, err)
			}
			if log == nil {
				t.Fatalf("UpdateAudioProgress(second=%d) returned nil log, want a log", tt.second)
			}
			if log.Second == nil {
				t.Errorf("log Second = nil, want %d", tt.second)
			} else if *log.Second != tt.second {
				t.Errorf("log Second = %d, want %d", *log.Second, tt.second)
			}
			if tt.item.StatusID != StatusRead {
				t.Errorf("StatusID = %d, want %d", tt.item.StatusID, StatusRead)
			}
			if tt.item.FinishDate == nil {
				t.Errorf("FinishDate is not set")
			}
		})
	}
}

func TestUpdateTextProgress(t *testing.T) {
	tests := []struct {
		name    string
		item    ShelfItem
		book    TextBook
		page    int
		wantLog *ReadingLog
	}{
		{
			name:    "regular page",
			item:    ShelfItem{UserID: 1, BookID: 2, StatusID: StatusReading},
			book:    TextBook{TotalPages: 100},
			page:    50,
			wantLog: &ReadingLog{UserID: 1, BookID: 2, Page: new(50)},
		},
		{
			name:    "zero page",
			item:    ShelfItem{UserID: 1, BookID: 2, StatusID: StatusReading},
			book:    TextBook{TotalPages: 100},
			page:    0,
			wantLog: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := tt.item.UpdateTextProgress(tt.book, tt.page)
			if err != nil {
				t.Fatalf("UpdateTextProgress(page=%d) error = %v, want nil", tt.page, err)
			}
			if tt.wantLog == nil {
				if log != nil {
					t.Errorf("UpdateTextProgress(page=%d) returned a log, want nil", tt.page)
				}
				return
			}
			if log == nil {
				t.Fatalf("UpdateTextProgress(page=%d) returned nil log, want a log", tt.page)
			}
			if log.UserID != tt.wantLog.UserID || log.BookID != tt.wantLog.BookID {
				t.Errorf("log UserID/BookID = %d/%d, want %d/%d", log.UserID, log.BookID, tt.wantLog.UserID, tt.wantLog.BookID)
			}
			if log.Page == nil {
				t.Errorf("log Page = nil, want %d", *tt.wantLog.Page)
			} else if *log.Page != *tt.wantLog.Page {
				t.Errorf("log Page = %d, want %d", *log.Page, *tt.wantLog.Page)
			}
			if log.Date.IsZero() {
				t.Errorf("log Date is not set")
			}
		})
	}
}

func TestUpdateTextProgressFinishes(t *testing.T) {
	tests := []struct {
		name string
		item ShelfItem
		book TextBook
		page int
	}{
		{
			name: "last page",
			item: ShelfItem{UserID: 1, BookID: 2, StatusID: StatusReading},
			book: TextBook{TotalPages: 100},
			page: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := tt.item.UpdateTextProgress(tt.book, tt.page)
			if err != nil {
				t.Fatalf("UpdateTextProgress(page=%d) error = %v, want nil", tt.page, err)
			}
			if log == nil {
				t.Fatalf("UpdateTextProgress(page=%d) returned nil log, want a log", tt.page)
			}
			if log.Page == nil {
				t.Errorf("log Page = nil, want %d", tt.page)
			} else if *log.Page != tt.page {
				t.Errorf("log Page = %d, want %d", *log.Page, tt.page)
			}
			if tt.item.StatusID != StatusRead {
				t.Errorf("StatusID = %d, want %d", tt.item.StatusID, StatusRead)
			}
			if tt.item.FinishDate == nil {
				t.Errorf("FinishDate is not set")
			}
		})
	}
}

func TestFinishErrors(t *testing.T) {
	start := time.Now().Add(-48 * time.Hour)
	tests := []struct {
		name    string
		item    ShelfItem
		date    time.Time
		wantErr error
	}{
		{
			name:    "finish date in future",
			item:    ShelfItem{},
			date:    time.Now().Add(24 * time.Hour),
			wantErr: ErrFinishDateInFuture,
		},
		{
			name:    "finish date before start",
			item:    ShelfItem{StartDate: &start},
			date:    start.Add(-24 * time.Hour),
			wantErr: ErrFinishPreceedsStart,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.item.Finish(tt.date)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Finish() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestFinish(t *testing.T) {
	start := time.Now().Add(-48 * time.Hour)
	finish := time.Now().Add(-24 * time.Hour)
	tests := []struct {
		name       string
		item       ShelfItem
		date       time.Time
		wantStatus int64
		wantStart  time.Time
		wantFinish time.Time
	}{
		{
			name:       "finish with existing start",
			item:       ShelfItem{StatusID: StatusReading, StartDate: &start},
			date:       finish,
			wantStatus: StatusRead,
			wantStart:  start,
			wantFinish: finish,
		},
		{
			name:       "finish without start",
			item:       ShelfItem{StatusID: StatusReading},
			date:       finish,
			wantStatus: StatusRead,
			wantStart:  finish,
			wantFinish: finish,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.item.Finish(tt.date)
			if err != nil {
				t.Fatalf("Finish() error = %v, want nil", err)
			}
			if tt.item.StatusID != tt.wantStatus {
				t.Errorf("StatusID = %d, want %d", tt.item.StatusID, tt.wantStatus)
			}
			if tt.item.StartDate == nil || !tt.item.StartDate.Equal(tt.wantStart) {
				t.Errorf("StartDate = %v, want %v", tt.item.StartDate, tt.wantStart)
			}
			if tt.item.FinishDate == nil || !tt.item.FinishDate.Equal(tt.wantFinish) {
				t.Errorf("FinishDate = %v, want %v", tt.item.FinishDate, tt.wantFinish)
			}
		})
	}
}

func TestChangeStatusErrors(t *testing.T) {
	tests := []struct {
		name     string
		item     ShelfItem
		statusID int64
		wantErr  error
	}{
		{
			name:     "unknown status",
			item:     ShelfItem{StatusID: StatusReading},
			statusID: 0,
			wantErr:  ErrUnknownStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.item.ChangeStatus(tt.statusID)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ChangeStatus(%d) error = %v, want %v", tt.statusID, err, tt.wantErr)
			}
		})
	}
}

func TestChangeStatus(t *testing.T) {
	tests := []struct {
		name       string
		item       ShelfItem
		statusID   int64
		wantStatus int64
	}{
		{
			name:       "change to read",
			item:       ShelfItem{StatusID: StatusReading},
			statusID:   StatusRead,
			wantStatus: StatusRead,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.item.ChangeStatus(tt.statusID)
			if err != nil {
				t.Fatalf("ChangeStatus(%d) error = %v, want nil", tt.statusID, err)
			}
			if tt.item.StatusID != tt.wantStatus {
				t.Errorf("StatusID = %d, want %d", tt.item.StatusID, tt.wantStatus)
			}
		})
	}
}

package domain

import (
	"errors"
	"time"
)

var (
	ErrNegativePageValue   = errors.New("page value must not be negative")
	ErrPageExceedsTotal    = errors.New("page value exceeds total pages")
	ErrFinishedBookUpdate  = errors.New("cannot update progress of a finished book")
	ErrFinishDateInFuture  = errors.New("finish date must not be in the future")
	ErrFinishPreceedsStart = errors.New("finish date precedes start date")
	ErrNegativeTimeValue   = errors.New("time value must not be negative")
	ErrTimeExceedsTotal    = errors.New("time value exceeds total duration")
	ErrUnknownStatus       = errors.New("unknown reading status")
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
	if page == 0 {
		return nil, nil
	}
	if page == book.TotalPages {
		if err := s.Finish(time.Now()); err != nil {
			return nil, err
		}
	}
	return &ReadingLog{
		UserID: s.UserID,
		BookID: s.BookID,
		Date:   time.Now(),
		Page:   &page,
	}, nil
}

func (s *ShelfItem) Finish(date time.Time) error {
	if date.After(time.Now()) {
		return ErrFinishDateInFuture
	}
	if s.StartDate != nil && date.Before(*s.StartDate) {
		return ErrFinishPreceedsStart
	}
	if s.StartDate == nil {
		s.StartDate = &date
	}
	s.FinishDate = &date
	s.StatusID = StatusRead
	return nil
}

func (s *ShelfItem) UpdateAudioProgress(book AudioBook, second int64) (*ReadingLog, error) {
	if second < 0 {
		return nil, ErrNegativeTimeValue
	}
	if second > book.Duration {
		return nil, ErrTimeExceedsTotal
	}
	if s.StatusID == StatusRead || s.StatusID == StatusAbandoned {
		return nil, ErrFinishedBookUpdate
	}
	if second == 0 {
		return nil, nil
	}
	if second == book.Duration {
		if err := s.Finish(time.Now()); err != nil {
			return nil, err
		}
	}
	return &ReadingLog{
		UserID: s.UserID,
		BookID: s.BookID,
		Date:   time.Now(),
		Second: &second,
	}, nil
}

func (s *ShelfItem) ChangeStatus(statusID int64) error {
	if statusID != StatusWantToRead && statusID != StatusReading && statusID != StatusRead && statusID != StatusAbandoned {
		return ErrUnknownStatus
	}
	s.StatusID = statusID
	return nil
}

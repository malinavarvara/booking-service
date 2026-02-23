package service

import (
	"booking-service/internal/model"
	"booking-service/internal/repository"
	"context"
	"errors"
)

var (
	ErrInvalidInterval = errors.New("invalid interval")
	ErrConflict        = errors.New("booking conflict")
)

type BookingService struct {
	repo *repository.BookingRepository
}

func NewBookingService(repo *repository.BookingRepository) *BookingService {
	return &BookingService{repo: repo}
}

//
// Создание бронирования
//
func (s *BookingService) CreateBooking(
	ctx context.Context,
	b *model.Booking,
) error {
	// 1. Проверка корректности интервала
	if !b.From.Before(b.To) {
		return ErrInvalidInterval
	}

	// 2. Проверка конфликта
	conflict, err := s.repo.HasConflict(ctx, b.PlaceID, b.From, b.To)
	if err != nil {
		return err
	}

	if conflict {
		return ErrConflict
	}

	// 3. Создание записи
	return s.repo.Create(ctx, b)
}

//
// Получение списка бронирований пользователя
//
func (s *BookingService) GetByUser(
	ctx context.Context,
	userID int,
) ([]model.Booking, error) {
	return s.repo.ListByUser(ctx, userID)
}

//
// Получение списка бронирований места
//
func (s *BookingService) GetByPlace(
	ctx context.Context,
	placeID int,
) ([]model.Booking, error) {
	return s.repo.ListByPlace(ctx, placeID)
}

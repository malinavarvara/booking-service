package repository

import (
	"booking-service/internal/model"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{db: db}
}

//
// Проверка пересечения полуинтервалов [from, to)
// Условие конфликта:
// new_from < existing_to AND existing_from < new_to
//
func (r *BookingRepository) HasConflict(
	ctx context.Context,
	placeID int,
	from, to interface{}, // используем interface{} чтобы принимать time.Time
) (bool, error) {
	var exists int

	err := r.db.QueryRow(ctx, `
		SELECT 1
		FROM bookings
		WHERE place_id = $1
		  AND $2 < time_to
		  AND time_from < $3
		LIMIT 1
	`, placeID, from, to).Scan(&exists)
	if err != nil {
		// Если записей нет — конфликта нет
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

//
// Создание бронирования
//
func (r *BookingRepository) Create(
	ctx context.Context,
	b *model.Booking,
) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO bookings (user_id, place_id, time_from, time_to)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, b.UserID, b.PlaceID, b.From, b.To).Scan(&b.ID)
}

//
// Получение бронирований пользователя
//
func (r *BookingRepository) ListByUser(
	ctx context.Context,
	userID int,
) ([]model.Booking, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, place_id, time_from, time_to
		FROM bookings
		WHERE user_id = $1
		ORDER BY time_from ASC, id ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []model.Booking

	for rows.Next() {
		var b model.Booking
		err := rows.Scan(
			&b.ID,
			&b.UserID,
			&b.PlaceID,
			&b.From,
			&b.To,
		)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}

	return bookings, rows.Err()
}

//
// Получение бронирований места
//
func (r *BookingRepository) ListByPlace(
	ctx context.Context,
	placeID int,
) ([]model.Booking, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, place_id, time_from, time_to
		FROM bookings
		WHERE place_id = $1
		ORDER BY time_from ASC, id ASC
	`, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []model.Booking

	for rows.Next() {
		var b model.Booking
		err := rows.Scan(
			&b.ID,
			&b.UserID,
			&b.PlaceID,
			&b.From,
			&b.To,
		)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}

	return bookings, rows.Err()
}

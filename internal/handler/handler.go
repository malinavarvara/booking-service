package handler

import (
	"booking-service/internal/model"
	"booking-service/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
)

type Handler struct {
	service *service.BookingService
}

func NewHandler(service *service.BookingService) *Handler {
	return &Handler{service: service}
}

//
// GET /ping
//
func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

//
// POST /book
//
func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	placeIDStr := query.Get("place_id")
	userIDStr := query.Get("user_id")
	fromStr := query.Get("from")
	toStr := query.Get("to")

	// Проверка обязательных параметров
	if placeIDStr == "" || userIDStr == "" || fromStr == "" || toStr == "" {
		http.Error(w, "missing parameters", http.StatusBadRequest)
		return
	}

	placeID, err := strconv.Atoi(placeIDStr)
	if err != nil {
		http.Error(w, "invalid place_id", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid user_id", http.StatusBadRequest)
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		http.Error(w, "invalid from", http.StatusBadRequest)
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		http.Error(w, "invalid to", http.StatusBadRequest)
		return
	}

	booking := &model.Booking{
		UserID:  userID,
		PlaceID: placeID,
		From:    from,
		To:      to,
	}

	err = h.service.CreateBooking(r.Context(), booking)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInterval) {
			http.Error(w, "invalid interval", http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrConflict) {
			w.WriteHeader(http.StatusConflict)
			return
		}

		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

//
// GET /booklist
//
func (h *Handler) ListBookings(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	userIDStr := query.Get("user_id")
	placeIDStr := query.Get("place_id")

	// Должен быть ровно один параметр
	if (userIDStr == "" && placeIDStr == "") ||
		(userIDStr != "" && placeIDStr != "") {
		http.Error(w, "invalid query params", http.StatusBadRequest)
		return
	}

	var (
		bookings []model.Booking
		err      error
	)

	if userIDStr != "" {
		userID, convErr := strconv.Atoi(userIDStr)
		if convErr != nil {
			http.Error(w, "invalid user_id", http.StatusBadRequest)
			return
		}
		bookings, err = h.service.GetByUser(r.Context(), userID)
	} else {
		placeID, convErr := strconv.Atoi(placeIDStr)
		if convErr != nil {
			http.Error(w, "invalid place_id", http.StatusBadRequest)
			return
		}
		bookings, err = h.service.GetByPlace(r.Context(), placeID)
	}

	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	response := struct {
		Bookings []model.Booking `json:"bookings"`
	}{
		Bookings: bookings,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

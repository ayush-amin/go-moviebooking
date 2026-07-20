package handler

import (
	"github.com/ayush-amin/go-boilerplate/internal/server"
	"github.com/ayush-amin/go-boilerplate/internal/service"
)

type Handlers struct {
	Health  *HealthHandler
	Movie   *MovieHandler
	Booking *BookingHandler
	OpenAPI *OpenAPIHandler
}

func NewHandlers(s *server.Server, services *service.Services) *Handlers {
	return &Handlers{
		Health:  NewHealthHandler(s),
		Movie:   NewMovieHandler(s, services.Movie),
		Booking: NewBookingHandler(s, services.Booking),
		OpenAPI: NewOpenAPIHandler(s),
	}
}

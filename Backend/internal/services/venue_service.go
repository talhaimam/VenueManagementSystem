package services

import (
	"lawn-management-system/internal/models"
	"lawn-management-system/internal/repository"
)

// VenueService handles business logic for venues
type VenueService struct {
	venueRepo *repository.VenueRepository
}

// NewVenueService creates a new venue service
func NewVenueService(venueRepo *repository.VenueRepository) *VenueService {
	return &VenueService{
		venueRepo: venueRepo,
	}
}

// GetAllVenues retrieves all venues
func (s *VenueService) GetAllVenues() ([]models.Venue, error) {
	return s.venueRepo.FindAll()
}

// GetVenueByID retrieves a venue by ID
func (s *VenueService) GetVenueByID(id int64) (*models.Venue, error) {
	return s.venueRepo.FindByID(id)
}

// CreateVenue creates a new venue with validation
func (s *VenueService) CreateVenue(venue *models.Venue) error {
	// Business logic and validation will be added here
	return s.venueRepo.Create(venue)
}

// UpdateVenue updates an existing venue
func (s *VenueService) UpdateVenue(venue *models.Venue) error {
	// Business logic and validation will be added here
	return s.venueRepo.Update(venue)
}

// DeleteVenue deletes a venue
func (s *VenueService) DeleteVenue(id int64) error {
	return s.venueRepo.Delete(id)
}

// GetVenuesByCountry retrieves venues filtered by country
func (s *VenueService) GetVenuesByCountry(country string) ([]models.Venue, error) {
	return s.venueRepo.FindByCountry(country)
}

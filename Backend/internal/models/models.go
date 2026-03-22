package models

import "time"

// Base model fields that will be embedded in other models
type BaseModel struct {
	ID        int64     `json:"id" db:"id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// User represents a user in the system
type User struct {
	BaseModel
	Email        string `json:"email" db:"email"`
	PasswordHash string `json:"-" db:"password_hash"`
	FirstName    string `json:"first_name" db:"first_name"`
	LastName     string `json:"last_name" db:"last_name"`
	UserType     string `json:"user_type" db:"user_type"` // "customer" or "administrator"
	Country      string `json:"country" db:"country"`
	IsActive     bool   `json:"is_active" db:"is_active"`
}

// Venue represents a marquee/lawn venue
type Venue struct {
	BaseModel
	AdminID     int64   `json:"admin_id" db:"admin_id"`
	Name        string  `json:"name" db:"name"`
	Description string  `json:"description" db:"description"`
	Location    string  `json:"location" db:"location"`
	Country     string  `json:"country" db:"country"`
	Capacity    int     `json:"capacity" db:"capacity"`
	PricePerDay float64 `json:"price_per_day" db:"price_per_day"`
	IsBiddable  bool    `json:"is_biddable" db:"is_biddable"`
	IsActive    bool    `json:"is_active" db:"is_active"`
	ImageURL    string  `json:"image_url" db:"image_url"`
}

// Booking represents a venue booking
type Booking struct {
	BaseModel
	VenueID     int64     `json:"venue_id" db:"venue_id"`
	UserID      int64     `json:"user_id" db:"user_id"`
	StartDate   time.Time `json:"start_date" db:"start_date"`
	EndDate     time.Time `json:"end_date" db:"end_date"`
	TotalAmount float64   `json:"total_amount" db:"total_amount"`
	Status      string    `json:"status" db:"status"` // "pending", "confirmed", "cancelled"
}

// Bid represents a bid on a biddable venue
type Bid struct {
	BaseModel
	VenueID   int64     `json:"venue_id" db:"venue_id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Amount    float64   `json:"amount" db:"amount"`
	StartDate time.Time `json:"start_date" db:"start_date"`
	EndDate   time.Time `json:"end_date" db:"end_date"`
	Status    string    `json:"status" db:"status"` // "active", "accepted", "rejected", "expired"
}

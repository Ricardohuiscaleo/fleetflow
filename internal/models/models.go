package models

import "time"

type Tenant struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type User struct {
	ID           int64     `json:"id"`
	TenantID     int64     `json:"tenant_id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	Role         string    `json:"role"`
	Phone        string    `json:"phone"`
	CreatedAt    time.Time `json:"created_at"`
}

type Vehicle struct {
	ID          int64     `json:"id"`
	TenantID    int64     `json:"tenant_id"`
	Plate       string    `json:"plate"`
	Brand       string    `json:"brand"`
	Model       string    `json:"model"`
	Year        int       `json:"year"`
	Type        string    `json:"type"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}

type GPSPosition struct {
	ID        int64     `json:"id"`
	VehicleID int64     `json:"vehicle_id"`
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	Speed     float64   `json:"speed"`
	Heading   float64   `json:"heading"`
	RecordedAt time.Time `json:"recorded_at"`
}

type TrackingCode struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	VehicleID int64     `json:"vehicle_id"`
	Code      string    `json:"code"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type Checklist struct {
	ID        int64              `json:"id"`
	TenantID  int64              `json:"tenant_id"`
	VehicleID int64              `json:"vehicle_id"`
	UserID    int64              `json:"user_id"`
	Type      string             `json:"type"`
	Items     []ChecklistItem    `json:"items"`
	Photos    []ChecklistPhoto   `json:"photos"`
	Notes     string             `json:"notes"`
	CreatedAt time.Time          `json:"created_at"`
}

type ChecklistItem struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Note   string `json:"note"`
}

type ChecklistPhoto struct {
	URL  string `json:"url"`
	Desc string `json:"desc"`
}

type FuelRecord struct {
	ID         int64     `json:"id"`
	TenantID   int64     `json:"tenant_id"`
	VehicleID  int64     `json:"vehicle_id"`
	UserID     int64     `json:"user_id"`
	Liters     float64   `json:"liters"`
	Amount     float64   `json:"amount"`
	Km         float64   `json:"km"`
	Station    string    `json:"station"`
	CreatedAt  time.Time `json:"created_at"`
}

type Maintenance struct {
	ID          int64     `json:"id"`
	TenantID    int64     `json:"tenant_id"`
	VehicleID   int64     `json:"vehicle_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	DueKm       float64   `json:"due_km"`
	DueDate     time.Time `json:"due_date"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Supply struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	VehicleID int64     `json:"vehicle_id"`
	Name      string    `json:"name"`
	Qty       int       `json:"qty"`
	MinQty    int       `json:"min_qty"`
	Unit      string    `json:"unit"`
	CreatedAt time.Time `json:"created_at"`
}

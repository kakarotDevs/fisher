package model

import "time"

type Order struct {
	ID              string     `db:"id"`
	UserID          *string    `db:"user_id"`
	Email           string     `db:"email"`
	CustomerName    string     `db:"customer_name"`
	AddressLine1    string     `db:"address_line1"`
	AddressLine2    string     `db:"address_line2"`
	City            string     `db:"city"`
	State           string     `db:"state"`
	PostalCode      string     `db:"postal_code"`
	Country         string     `db:"country"`
	Status          string     `db:"status"`
	Subtotal        int        `db:"subtotal"`
	Tax             int        `db:"tax"`
	Shipping        int        `db:"shipping"`
	Total           int        `db:"total"`
	Currency        string     `db:"currency"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
	PaidAt          *time.Time `db:"paid_at"`
	FulfilledAt     *time.Time `db:"fulfilled_at"`
	TrackingNumber  *string    `db:"tracking_number"`
	Carrier         *string    `db:"carrier"`
	Notes           *string    `db:"notes"`
}

type OrderItem struct {
	ID        string `db:"id"`
	OrderID   string `db:"order_id"`
	ProductID string `db:"product_id"`
	Name      string `db:"name"`
	Quantity  int    `db:"quantity"`
	UnitPrice int    `db:"unit_price"`
	LineTotal int    `db:"line_total"`
}

const (
	OrderStatusPending   = "pending"
	OrderStatusPaid      = "paid"
	OrderStatusFulfilled = "fulfilled"
	OrderStatusCancelled = "cancelled"
)

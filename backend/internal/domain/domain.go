// Package domain holds the core business types and rules.
package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrProductNotFound    = errors.New("product not found")
	ErrProductUnavailable = errors.New("product is not available for order")
)

// Availability describes whether a product can be ordered right now.
type Availability string

const (
	AvailabilityInStock    Availability = "in_stock"
	AvailabilityOnOrder    Availability = "on_order"
	AvailabilityOutOfStock Availability = "out_of_stock"
)

// Unit describes what one item of a product means.
type Unit string

const (
	UnitKilogram Unit = "kg"
	UnitPiece    Unit = "piece"
)

// Category is a catalog section shown on the site.
type Category struct {
	Slug     string    `json:"slug"`
	Name     string    `json:"name"`
	Products []Product `json:"products"`
}

// Product is a catalog card stored in the database.
type Product struct {
	ID             int64        `json:"id"`
	CategorySlug   string       `json:"category_slug"`
	Slug           string       `json:"slug"`
	Name           string       `json:"name"`
	Badge          string       `json:"badge,omitempty"`
	WeightPerPiece string       `json:"weight_per_piece,omitempty"`
	PiecesPerKg    string       `json:"pieces_per_kg,omitempty"`
	Composition    string       `json:"composition,omitempty"`
	PackageInfo    string       `json:"package_info,omitempty"`
	Description    string       `json:"description,omitempty"`
	Unit           Unit         `json:"unit"`
	PriceKopecks   int64        `json:"price_kopecks"`
	Availability   Availability `json:"availability"`
	PhotoURL       string       `json:"photo_url"`
}

// CrayfishSize is one row of the size chart.
type CrayfishSize struct {
	Code        string `json:"code"`
	Length      string `json:"length"`
	Weight      string `json:"weight"`
	PiecesPerKg string `json:"pieces_per_kg"`
	// IllustrationHeight is a relative height in pixels for the size chart.
	IllustrationHeight int `json:"illustration_height"`
}

// Contact is a public contact channel or link.
type Contact struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Value string `json:"value"`
	URL   string `json:"url"`
}

// OrderStatus is the lifecycle state of a customer request.
type OrderStatus string

const (
	OrderNew       OrderStatus = "new"
	OrderConfirmed OrderStatus = "confirmed"
	OrderPaid      OrderStatus = "paid"
	OrderCompleted OrderStatus = "completed"
	OrderCancelled OrderStatus = "cancelled"
)

// Customer holds the contact details submitted with an order.
type Customer struct {
	Name          string `json:"name"`
	Phone         string `json:"phone"`
	Email         string `json:"email,omitempty"`
	ContactMethod string `json:"contact_method"`
}

// Fulfillment describes how the customer wants to receive the order.
type Fulfillment struct {
	Method    string `json:"method"` // delivery | pickup
	Address   string `json:"address,omitempty"`
	DesiredAt string `json:"desired_at,omitempty"`
}

// OrderItemInput is a requested product and quantity.
type OrderItemInput struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

// CreateOrderParams is the data needed to place a new order.
type CreateOrderParams struct {
	Customer    Customer
	Fulfillment Fulfillment
	Comment     string
	Items       []OrderItemInput
}

// OrderItem is a stored order line with a snapshot of the product.
type OrderItem struct {
	ProductID        int64  `json:"product_id"`
	ProductName      string `json:"product_name"`
	Unit             Unit   `json:"unit"`
	PriceKopecks     int64  `json:"price_kopecks"`
	Quantity         int    `json:"quantity"`
	LineTotalKopecks int64  `json:"line_total_kopecks"`
}

// Order is a stored customer request.
type Order struct {
	ID           int64       `json:"-"`
	Number       string      `json:"number"`
	Status       OrderStatus `json:"status"`
	TotalKopecks int64       `json:"total_kopecks"`
	ItemsCount   int         `json:"items_count"`
	Items        []OrderItem `json:"items"`
	Customer     Customer    `json:"-"`
	Fulfillment  Fulfillment `json:"-"`
	Comment      string      `json:"-"`
	CreatedAt    time.Time   `json:"created_at"`
}

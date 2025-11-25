package models

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name" validate:"required"`
	Description    string    `json:"description"`
	Brand          string    `json:"brand" validate:"required"`
	Category       string    `json:"category" validate:"required"`
	Price          float64   `json:"price" validate:"required"`
	GenderTarget   string    `json:"gender_target" validate:"required,oneof:male female unisex"`
	StockQuantity  int       `json:"stock_quantity" validate:"required,min=0"`
	ImageURL       string    `json:"image_url"`
	FragranceNotes string    `json:"fragrance_notes"`
	Volume         int       `json:"volume" validate:"required,min=0"`
	IsFeatured     bool      `json:"is_featured"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateProductRequest struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name" validate:"required"`
	Description    string    `json:"description"`
	Brand          string    `json:"brand" validate:"required"`
	Category       string    `json:"category" validate:"required"`
	Price          float64   `json:"price" validate:"required"`
	GenderTarget   string    `json:"gender_target" validate:"required,oneof:male female unisex"`
	StockQuantity  int       `json:"stock_quantity" validate:"required,min=0"`
	ImageURL       string    `json:"image_url"`
	FragranceNotes string    `json:"fragrance_notes"`
	Volume         int       `json:"volume" validate:"required,min=0"`
	IsFeatured     bool      `json:"is_featured"`
}

type UpdateProductRequest struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name" validate:"required"`
	Description    string    `json:"description"`
	Brand          string    `json:"brand" validate:"required"`
	Category       string    `json:"category" validate:"required"`
	Price          float64   `json:"price" validate:"required"`
	GenderTarget   string    `json:"gender_target" validate:"required,oneof:male female unisex"`
	StockQuantity  int       `json:"stock_quantity" validate:"required,min=0"`
	ImageURL       string    `json:"image_url"`
	FragranceNotes string    `json:"fragrance_notes"`
	Volume         int       `json:"volume" validate:"required,min=0"`
	IsFeatured     bool      `json:"is_featured"`
}

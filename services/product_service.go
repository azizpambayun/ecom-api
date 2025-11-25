package services

import (
	"time"

	"github.com/azizpambayun/ecom-api/models"
	"github.com/azizpambayun/ecom-api/repositories"
	"github.com/google/uuid"
)

type ProductService struct {
	Repo *repositories.ProductRepository
}

func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{Repo: repo}
}

func (s *ProductService) CreateProduct(req *models.CreateProductRequest) (*models.Product, error) {

	product := &models.Product{
		ID:             uuid.New(),
		Name:           req.Name,
		Description:    req.Description,
		Brand:          req.Brand,
		Category:       req.Category,
		Price:          req.Price,
		GenderTarget:   req.GenderTarget,
		StockQuantity:  req.StockQuantity,
		ImageURL:       req.ImageURL,
		FragranceNotes: req.FragranceNotes,
		Volume:         req.Volume,
		IsFeatured:     req.IsFeatured,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	err := s.Repo.Create(product)
	if err != nil {
		return nil, err
	}

	return product, nil

}

func (s *ProductService) GetAllProducts() ([]models.Product, error) {
	return s.Repo.GetAll()
}

func (s *ProductService) GetProductByID(id uuid.UUID) (*models.Product, error) {
	return s.Repo.GetByID(id)
}

func (s *ProductService) UpdateProduct(id uuid.UUID, req *models.UpdateProductRequest) (*models.Product, error) {

	existingProduct, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if existingProduct == nil {
		return nil, nil
	}

	if req.Name != "" {
		existingProduct.Name = req.Name
	}

	if req.Description != "" {
		existingProduct.Description = req.Description
	}

	if req.Brand != "" {
		existingProduct.Brand = req.Brand
	}

	if req.Category != "" {
		existingProduct.Category = req.Category
	}

	if req.GenderTarget != "" {
		existingProduct.GenderTarget = req.GenderTarget
	}

	if req.Price > 0 {
		existingProduct.Price = req.Price
	}

	if req.StockQuantity >= 0 {
		existingProduct.StockQuantity = req.StockQuantity
	}

	if req.ImageURL != "" {
		existingProduct.ImageURL = req.ImageURL
	}

	if req.FragranceNotes != "" {
		existingProduct.FragranceNotes = req.FragranceNotes
	}

	if req.Volume > 0 {
		existingProduct.Volume = req.Volume
	}

	existingProduct.IsFeatured = req.IsFeatured
	existingProduct.UpdatedAt = time.Now()

	err = s.Repo.Update(id, existingProduct)
	if err != nil {
		return nil, err
	}
	return existingProduct, nil
}

func (s *ProductService) DeleteProduct(id uuid.UUID) error {
	return s.Repo.Delete(id)
}

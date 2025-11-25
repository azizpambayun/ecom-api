package repositories

import (
	"database/sql"

	"github.com/azizpambayun/ecom-api/models"
	"github.com/google/uuid"
)

type ProductRepository struct {
	DB *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{DB: db}
}

func (r *ProductRepository) Create(product *models.Product) error {
	query := `
		INSERT INTO products (
		id, name, description, brand, category, price, gender_target, 
		stock_quantity,image_url, fragrance_notes, volume, is_featured,
		created_at, updated_at) VALUES (
		$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

	_, err := r.DB.Exec(query,
		product.ID, product.Name, product.Description, product.Brand, product.Category,
		product.Price, product.GenderTarget, product.StockQuantity, product.ImageURL,
		product.FragranceNotes, product.Volume, product.IsFeatured, product.CreatedAt,
		product.UpdatedAt)

	return err
}

func (r *ProductRepository) GetAll() ([]models.Product, error) {
	query := `SELECT * FROM products ORDER BY created_at DESC`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Brand, &p.Category,
			&p.GenderTarget, &p.Price, &p.StockQuantity, &p.ImageURL,
			&p.FragranceNotes, &p.Volume, &p.IsFeatured, &p.CreatedAt, &p.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) GetByID(id uuid.UUID) (*models.Product, error) {
	query := `SELECT * FROM products WHERE id = $1`

	var p models.Product

	err := r.DB.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.Brand, &p.Category,
		&p.GenderTarget, &p.Price, &p.StockQuantity, &p.ImageURL,
		&p.FragranceNotes, &p.Volume, &p.IsFeatured, &p.CreatedAt, &p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &p, err
}

func (r *ProductRepository) Update(id uuid.UUID, product *models.Product) error {
	query := `
	UPDATE products SET name = $2, description = $3, brand = $4, category = $5,
	gender_target = $6, price = $7, stock_quantity = $8, image_url = $9,
	fragrance_notes = $10, volume = $11, is_featured = $12, updated_at = $13
	WHERE id = $1`

	result, err := r.DB.Exec(query, id, product.Name, product.Description,
		product.Brand, product.Category, product.GenderTarget, product.Price,
		product.StockQuantity, product.ImageURL, product.FragranceNotes, product.Volume,
		product.IsFeatured, product.UpdatedAt)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *ProductRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM products WHERE id = $1`
	result, err := r.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

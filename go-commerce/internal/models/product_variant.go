package models

import (
	"database/sql"
	"encoding/json"
)

// ProductVariant represents different variations of a product
type ProductVariant struct {
	ID          int                    `json:"id"`
	ProductID   int                    `json:"productId"`
	Name        string                 `json:"name"`
	SKU         string                 `json:"sku"`
	Price       float64                `json:"price"`
	Stock       int                    `json:"stock"`
	Attributes  map[string]interface{} `json:"attributes"`
	ImageURL    string                 `json:"imageUrl"`
	IsActive    bool                   `json:"isActive"`
	CreatedAt   string                 `json:"createdAt"`
	UpdatedAt   string                 `json:"updatedAt"`
}

// ProductAttribute represents product attributes like size, color, etc.
type ProductAttribute struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"` // text, number, select, color, size
	Required bool   `json:"required"`
	Options  string `json:"options"` // JSON array for select options
}

// CreateProductVariant creates a new product variant
func CreateProductVariant(db *sql.DB, variant ProductVariant) (*ProductVariant, error) {
	attributesJSON, err := json.Marshal(variant.Attributes)
	if err != nil {
		return nil, err
	}

	res, err := db.Exec(`
		INSERT INTO product_variants (product_id, name, sku, price, stock, attributes, image_url, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, variant.ProductID, variant.Name, variant.SKU, variant.Price, variant.Stock, 
		string(attributesJSON), variant.ImageURL, variant.IsActive)
	
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	variant.ID = int(id)
	return &variant, nil
}

// GetProductVariants retrieves all variants for a product
func GetProductVariants(db *sql.DB, productID int) ([]ProductVariant, error) {
	rows, err := db.Query(`
		SELECT id, product_id, name, sku, price, stock, attributes, image_url, is_active, created_at, updated_at
		FROM product_variants 
		WHERE product_id = ? AND is_active = 1
		ORDER BY created_at DESC
	`, productID)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var variants []ProductVariant
	for rows.Next() {
		var variant ProductVariant
		var attributesJSON string
		
		err := rows.Scan(&variant.ID, &variant.ProductID, &variant.Name, &variant.SKU,
			&variant.Price, &variant.Stock, &attributesJSON, &variant.ImageURL,
			&variant.IsActive, &variant.CreatedAt, &variant.UpdatedAt)
		
		if err != nil {
			return nil, err
		}

		// Parse attributes JSON
		if err := json.Unmarshal([]byte(attributesJSON), &variant.Attributes); err != nil {
			variant.Attributes = make(map[string]interface{})
		}

		variants = append(variants, variant)
	}

	return variants, nil
}

// GetProductVariant retrieves a single product variant
func GetProductVariant(db *sql.DB, variantID int) (*ProductVariant, error) {
	row := db.QueryRow(`
		SELECT id, product_id, name, sku, price, stock, attributes, image_url, is_active, created_at, updated_at
		FROM product_variants 
		WHERE id = ?
	`, variantID)

	var variant ProductVariant
	var attributesJSON string
	
	err := row.Scan(&variant.ID, &variant.ProductID, &variant.Name, &variant.SKU,
		&variant.Price, &variant.Stock, &attributesJSON, &variant.ImageURL,
		&variant.IsActive, &variant.CreatedAt, &variant.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Parse attributes JSON
	if err := json.Unmarshal([]byte(attributesJSON), &variant.Attributes); err != nil {
		variant.Attributes = make(map[string]interface{})
	}

	return &variant, nil
}

// UpdateProductVariantStock updates the stock for a product variant
func UpdateProductVariantStock(db *sql.DB, variantID int, newStock int) error {
	_, err := db.Exec(`
		UPDATE product_variants 
		SET stock = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`, newStock, variantID)
	
	return err
}

// DecreaseProductVariantStock decreases stock by the specified amount
func DecreaseProductVariantStock(db *sql.DB, variantID int, quantity int) error {
	_, err := db.Exec(`
		UPDATE product_variants 
		SET stock = stock - ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ? AND stock >= ?
	`, quantity, variantID, quantity)
	
	return err
}

// CreateProductAttribute creates a new product attribute
func CreateProductAttribute(db *sql.DB, attr ProductAttribute) (*ProductAttribute, error) {
	res, err := db.Exec(`
		INSERT INTO product_attributes (name, type, required, options)
		VALUES (?, ?, ?, ?)
	`, attr.Name, attr.Type, attr.Required, attr.Options)
	
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	attr.ID = int(id)
	return &attr, nil
}

// GetProductAttributes retrieves all product attributes
func GetProductAttributes(db *sql.DB) ([]ProductAttribute, error) {
	rows, err := db.Query(`
		SELECT id, name, type, required, options
		FROM product_attributes
		ORDER BY name
	`)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attributes []ProductAttribute
	for rows.Next() {
		var attr ProductAttribute
		err := rows.Scan(&attr.ID, &attr.Name, &attr.Type, &attr.Required, &attr.Options)
		if err != nil {
			return nil, err
		}
		attributes = append(attributes, attr)
	}

	return attributes, nil
}
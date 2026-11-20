package main

import "database/sql"

type Product struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Price        int    `json:"price"`
	Stock        int    `json:"stock"`
	CategoryID   int    `json:"category_id"`
	CategoryName string `json:"category_name"`
	Description  string `json:"description"`
	ImageURL     string `json:"image_url"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type AuthRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type PublicUser struct {
	ID       int    `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}
const productSelect = `
	SELECT products.id, products.name, products.price, products.stock,
	       COALESCE(products.category_id, 0), COALESCE(categories.name, ''),
	       products.description, products.image_url
	FROM products
	LEFT JOIN categories ON products.category_id = categories.id
`

func scanProducts(rows *sql.Rows) ([]Product, error) {
	products := make([]Product, 0)

	for rows.Next() {
		var product Product
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Price,
			&product.Stock,
			&product.CategoryID,
			&product.CategoryName,
			&product.Description,
			&product.ImageURL,
		); err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

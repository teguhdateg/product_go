package productsmodel

import (
	"go-web-native/config"
	"go-web-native/entities"
)

func GetAll() []entities.Product {
	rows, err := config.DB.Query(`
	SELECT p.id, p.name, c.id, c.name, p.stock, p.description, p.created_at, p.updated_at
FROM products p
JOIN categories c ON p.category_id = c.id
	`)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var products []entities.Product
	for rows.Next() {
		var product entities.Product
		err := rows.Scan(
			&product.Id,
			&product.Name,
			&product.Category.Id,
			&product.Category.Name,
			&product.Stock,
			&product.Description,
			&product.CreatedAt,
			&product.UpdatedAt,
		)

		if err != nil {
			panic(err)
		}
		products = append(products, product)
	}

	return products
}

func Create(product entities.Product) bool {
	result, err := config.DB.Exec(`
		INSERT INTO products (name, category_id, stock, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, product.Name, product.Category.Id, product.Stock, product.Description, product.CreatedAt, product.UpdatedAt)

	if err != nil {
		panic(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(err)
	}

	return rowsAffected > 0
}

func Detail(id int) entities.Product {
	row := config.DB.QueryRow(`
		SELECT p.id, p.name, c.id, c.name, p.stock, p.description, p.created_at, p.updated_at
		FROM products p
		JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1
	`, id)

	var product entities.Product
	err := row.Scan(
		&product.Id,
		&product.Name,
		&product.Category.Id,
		&product.Category.Name,
		&product.Stock,
		&product.Description,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if err != nil {
		panic(err)
	}

	return product
}

func Update(id int, product entities.Product) bool {
	result, err := config.DB.Exec(`
		UPDATE products
		SET name = $1, category_id = $2, stock = $3, description = $4, updated_at = $5
		WHERE id = $6
	`, product.Name, product.Category.Id, product.Stock, product.Description, product.UpdatedAt, id)

	if err != nil {
		panic(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(err)
	}

	return rowsAffected > 0
}

func Delete(id int) (bool, error) {
	result, err := config.DB.Exec(`
		DELETE FROM products WHERE id = $1
	`, id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

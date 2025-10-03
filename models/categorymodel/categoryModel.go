package categorymodel

import (
	"go-web-native/config"
	"go-web-native/entities"
)

func GetAll() []entities.Category {
	rows, err := config.DB.Query("SELECT * FROM categories")

	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var categories []entities.Category
	for rows.Next() {
		var category entities.Category
		err := rows.Scan(&category.Id, &category.Name, &category.CreatedAt, &category.UpdatedAt)
		if err != nil {
			panic(err)
		}
		categories = append(categories, category)
	}

	return categories
}

func Create(category entities.Category) bool {
	query := `
        INSERT INTO categories (name, created_at, updated_at)
        VALUES ($1, $2, $3)
        RETURNING id
    `

	var lastInsertId int
	err := config.DB.QueryRow(query, category.Name, category.CreatedAt, category.UpdatedAt).Scan(&lastInsertId)
	if err != nil {
		panic(err)
	}

	return lastInsertId > 0
}
func Detail(id int) entities.Category {
	var category entities.Category
	query := "SELECT id, name, created_at, updated_at FROM categories WHERE id=$1"
	err := config.DB.QueryRow(query, id).Scan(
		&category.Id,
		&category.Name,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
	if err != nil {
		panic(err)
	}
	return category
}

func Update(id int, category entities.Category) bool {
	result, err := config.DB.Exec(`
        UPDATE categories
        SET name = $1, updated_at = NOW()
        WHERE id = $2
    `, category.Name, id)
	if err != nil {
		panic(err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		panic(err)
	}

	return rows > 0
}

func Delete(id int) (bool, error) {
	result, err := config.DB.Exec(`
        DELETE FROM categories WHERE id = $1
    `, id)
	if err != nil {
		return false, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rows > 0, nil
}

package Tools

import (
	"database/sql"
	"log"

	Models "forum/models"
)

func ReadCategory(rows *sql.Rows) []Models.Category {
	var category Models.Category
	var categories []Models.Category
	for rows.Next() {
		err := rows.Scan(&category.ID, &category.Content)
		if err != nil {
			HandleError(err, "Scanning tables categories from db")
			return categories
		}
		categories = append(categories, category)
	}
	return categories
}

func CreateCategory(Content string) {
	db := OpenDB()
	stmt, err := db.Prepare("INSERT INTO categories(content) values(?)")
	if err != nil {
		HandleError(err, "preparing insertion of category")
		return
	}
	res, err := stmt.Exec(Content)
	if err != nil {
		HandleError(err, "Excecuting insertion of category")
		return
	}
	res.RowsAffected()
	log.Printf("category:%s created\n", Content)
	db.Close()
}

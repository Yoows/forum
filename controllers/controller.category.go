package Controllers

import (
	"database/sql"
	"log"

	Models "forum/models"
	Tools "forum/tools"
)

func ReadCategory(rows *sql.Rows) []Models.Category {
	var category Models.Category
	var categories []Models.Category
	for rows.Next() {
		err := rows.Scan(&category.ID, &category.Content)
		Tools.HandleError(err, "Scanning tables categories from db")
		categories = append(categories, category)
	}
	return categories
}

func CreateCategory(Content string) {
	db := Tools.OpenDB()
	stmt, err := db.Prepare("INSERT INTO categories(content) values(?)")
	Tools.HandleError(err, "preparing insertion of category")
	res, err := stmt.Exec(Content)
	Tools.HandleError(err, "Excecuting insertion of category")
	affected, _ := res.RowsAffected()
	_ = affected
	log.Printf("category:%s created\n", Content)
	db.Close()
}

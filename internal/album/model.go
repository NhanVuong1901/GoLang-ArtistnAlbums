package album

import (
	"server1/internal/database"
)

type album struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Artist  string  `json:"artist"`
	Price   float64 `json:"price"`
	OwnerID string  `json:"owner_id"`
}

type albumForPatch struct {
	Title  *string  `json:"title"`
	Artist *string  `json:"artist"`
	Price  *float64 `json:"price"`
}

/*
var albums = []album{
	{ID: "1", Title: "Thriller", Artist: "Michael Jackson", Price: 1500.99, OwnerID: "u3"},
	{ID: "2", Title: "Back in Black", Artist: "AC/DC", Price: 2500.99, OwnerID: "u3"},
	{ID: "3", Title: "The Bodyguard", Artist: "Whitney Houston", Price: 3500.99, OwnerID: "u3"},
}
*/

// ================== DB VERSION ==================

func GetAll() []album {
	rows, err := database.DB.Query("SELECT id, title, artist, price, owner_id FROM albums")
	if err != nil {
		return []album{}
	}
	defer rows.Close()

	var result []album

	for rows.Next() {
		var a album
		if err := rows.Scan(&a.ID, &a.Title, &a.Artist, &a.Price, &a.OwnerID); err != nil {
			continue
		}
		result = append(result, a)
	}

	return result
}

func GetOne(id string) *album {
	row := database.DB.QueryRow("SELECT id, title, artist, price, owner_id FROM albums WHERE id=?", id)

	var a album
	err := row.Scan(&a.ID, &a.Title, &a.Artist, &a.Price, &a.OwnerID)
	if err != nil {
		return nil
	}

	return &a
}

func CreateOne(a album) album {
	_, err := database.DB.Exec(
		"INSERT INTO albums(id, title, artist, price, owner_id) VALUES (?, ?, ?, ?, ?)",
		a.ID, a.Title, a.Artist, a.Price, a.OwnerID,
	)

	if err != nil {
		panic(err)
	}

	return a
}

func UpdateOne(id string, updated album) (*album, bool) {
	_, err := database.DB.Exec(
		"UPDATE albums SET title=?, artist=?, price=? WHERE id=?",
		updated.Title, updated.Artist, updated.Price, id,
	)

	if err != nil {
		return nil, false
	}

	updated.ID = id
	return &updated, true
}

func UpdatePatchOne(id string, updated albumForPatch) (*album, bool) {
	existing := GetOne(id)
	if existing == nil {
		return nil, false
	}

	// merge data
	if updated.Title != nil {
		existing.Title = *updated.Title
	}
	if updated.Artist != nil {
		existing.Artist = *updated.Artist
	}
	if updated.Price != nil {
		existing.Price = *updated.Price
	}

	_, err := database.DB.Exec(
		"UPDATE albums SET title=?, artist=?, price=? WHERE id=?",
		existing.Title, existing.Artist, existing.Price, id,
	)

	if err != nil {
		return nil, false
	}

	return existing, true
}

func DeleteOne(id string) bool {
	result, err := database.DB.Exec("DELETE FROM albums WHERE id=?", id)
	if err != nil {
		return false
	}

	rows, _ := result.RowsAffected()
	return rows > 0
}
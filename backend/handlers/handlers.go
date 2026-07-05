package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"price-tracker/db"
	"price-tracker/scraper"
)

type Item struct {
	ID           int     `json:"id"`
	URL          string  `json:"url"`
	Name         string  `json:"name"`
	CurrentPrice float64 `json:"current_price"`
	Currency     string  `json:"currency"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

type PricePoint struct {
	Price     float64 `json:"price"`
	CheckedAt string  `json:"checked_at"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// AddItem handles POST /api/items
// Accepts {"url": "..."}, scrapes the page, and stores the item + initial price.
func AddItem(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.URL == "" {
		writeError(w, http.StatusBadRequest, "request body must be {\"url\": \"...\"}")
		return
	}

	result, err := scraper.Scrape(body.URL)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	// upsert: if the URL already exists, just update the price
	row := db.DB.QueryRow(`SELECT id FROM items WHERE url = ?`, body.URL)
	var existingID int
	if err := row.Scan(&existingID); err == nil {
		db.DB.Exec(
			`UPDATE items SET current_price=?, name=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
			result.Price, result.Name, existingID,
		)
		db.DB.Exec(
			`INSERT INTO price_history (item_id, price) VALUES (?, ?)`,
			existingID, result.Price,
		)
		item := fetchItem(existingID)
		writeJSON(w, http.StatusOK, item)
		return
	}

	res, err := db.DB.Exec(
		`INSERT INTO items (url, name, current_price, currency) VALUES (?, ?, ?, ?)`,
		body.URL, result.Name, result.Price, result.Currency,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	id, _ := res.LastInsertId()
	db.DB.Exec(`INSERT INTO price_history (item_id, price) VALUES (?, ?)`, id, result.Price)

	writeJSON(w, http.StatusCreated, fetchItem(int(id)))
}

// GetItems handles GET /api/items — returns all tracked items.
func GetItems(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(
		`SELECT id, url, name, current_price, currency, created_at, updated_at FROM items ORDER BY created_at DESC`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	items := []Item{}
	for rows.Next() {
		var it Item
		rows.Scan(&it.ID, &it.URL, &it.Name, &it.CurrentPrice, &it.Currency, &it.CreatedAt, &it.UpdatedAt)
		items = append(items, it)
	}
	writeJSON(w, http.StatusOK, items)
}

// GetPriceHistory handles GET /api/items/{id}/history
func GetPriceHistory(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid item id")
		return
	}

	rows, err := db.DB.Query(
		`SELECT price, checked_at FROM price_history WHERE item_id=? ORDER BY checked_at ASC`,
		id,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	points := []PricePoint{}
	for rows.Next() {
		var p PricePoint
		rows.Scan(&p.Price, &p.CheckedAt)
		points = append(points, p)
	}
	writeJSON(w, http.StatusOK, points)
}

// DeleteItem handles DELETE /api/items/{id}
func DeleteItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid item id")
		return
	}
	db.DB.Exec(`DELETE FROM price_history WHERE item_id=?`, id)
	db.DB.Exec(`DELETE FROM items WHERE id=?`, id)
	w.WriteHeader(http.StatusNoContent)
}

func fetchItem(id int) *Item {
	var it Item
	db.DB.QueryRow(
		`SELECT id, url, name, current_price, currency, created_at, updated_at FROM items WHERE id=?`, id,
	).Scan(&it.ID, &it.URL, &it.Name, &it.CurrentPrice, &it.Currency, &it.CreatedAt, &it.UpdatedAt)
	return &it
}

func nullableString(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}

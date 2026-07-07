// seed inserts a demo item with 35 days of realistic price history into the
// live database so you can see what the historical price chart looks like.
// Run once from the backend/ directory:
//
//	go run seed/main.go
package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "./price_tracker.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	const (
		demoURL  = "https://shop.lululemon.com/p/womens-define-jacket/LW4AJAS-demo"
		demoName = "Demo – Lululemon Define Jacket (Nulu)"
	)

	// remove any previous demo entry so this script is idempotent
	var existingID int
	err = db.QueryRow(`SELECT id FROM items WHERE url=?`, demoURL).Scan(&existingID)
	if err == nil {
		db.Exec(`DELETE FROM price_history WHERE item_id=?`, existingID)
		db.Exec(`DELETE FROM items WHERE id=?`, existingID)
		log.Println("removed previous demo entry")
	}

	// 35 days of price history — starts high, two sale events, ends at a low
	// day 0 = 35 days ago, day 34 = today
	priceHistory := []float64{
		148, 148, 148, 148, 148, // week 1: full price
		145, 138, 138, 138, 138, // week 2: first dip
		138, 138, 128, 128, 128, // week 3: small sale starts
		128, 119, 119, 119, 128, // week 4: sale, then bounces back
		128, 128, 118, 118, 118, // week 5: second sale
		109, 109, 109, 104, 104, // week 6: deeper discount
		104, 99, 99, 94, 94,    // week 7: clearance pricing
	}

	currentPrice := priceHistory[len(priceHistory)-1]

	res, err := db.Exec(
		`INSERT INTO items (url, name, current_price, currency, created_at, updated_at)
		 VALUES (?, ?, ?, 'USD',
		   datetime('now', '-35 days'),
		   datetime('now', '-1 days'))`,
		demoURL, demoName, currentPrice,
	)
	if err != nil {
		log.Fatalf("failed to insert demo item: %v", err)
	}
	itemID, _ := res.LastInsertId()

	now := time.Now().UTC()
	total := len(priceHistory)
	for i, price := range priceHistory {
		daysAgo := total - 1 - i
		ts := now.AddDate(0, 0, -daysAgo).Format("2006-01-02 15:04:05")
		_, err := db.Exec(
			`INSERT INTO price_history (item_id, price, checked_at) VALUES (?, ?, ?)`,
			itemID, price, ts,
		)
		if err != nil {
			log.Fatalf("failed to insert price point %d: %v", i, err)
		}
	}

	fmt.Printf("✓ Inserted demo item (id=%d) with %d price points.\n", itemID, total)
	fmt.Printf("  Name:          %s\n", demoName)
	fmt.Printf("  Starting price: $%.2f\n", priceHistory[0])
	fmt.Printf("  Current price:  $%.2f\n", currentPrice)
	fmt.Println("\nRefresh the UI to see it, then click 'Historical Price' to view the chart.")
	fmt.Println("Delete it from the UI whenever you're done.")
}

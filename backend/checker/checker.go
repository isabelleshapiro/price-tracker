package checker

import (
	"log"
	"time"

	"price-tracker/db"
	"price-tracker/email"
	"price-tracker/scraper"
)

// Start launches the price checker in the background. It waits until
// 9am the next morning, then checks every 48 hours after that.
func Start() {
	go func() {
		waitUntilNextRun()
		for {
			log.Println("[checker] running price check")
			checkAll()
			time.Sleep(48 * time.Hour)
		}
	}()
}

// waitUntilNextRun sleeps until 9:00am Eastern the next morning.
func waitUntilNextRun() {
	now := time.Now()
	next := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location())
	if now.After(next) {
		next = next.Add(24 * time.Hour)
	}
	delay := next.Sub(now)
	log.Printf("[checker] next price check scheduled in %s (at %s)", delay.Round(time.Minute), next.Format("2006-01-02 15:04"))
	time.Sleep(delay)
}

// checkAll re-scrapes every tracked item and sends an email if the price dropped.
func checkAll() {
	rows, err := db.DB.Query(`SELECT id, url, name, current_price FROM items`)
	if err != nil {
		log.Printf("[checker] failed to query items: %v", err)
		return
	}
	defer rows.Close()

	type item struct {
		id           int
		url          string
		name         string
		currentPrice float64
	}

	var items []item
	for rows.Next() {
		var it item
		rows.Scan(&it.id, &it.url, &it.name, &it.currentPrice)
		items = append(items, it)
	}

	for _, it := range items {
		log.Printf("[checker] checking %s", it.name)

		result, err := scraper.Scrape(it.url)
		if err != nil {
			log.Printf("[checker] scrape failed for %s: %v", it.name, err)
			continue
		}

		// save the new price to history regardless of whether it changed
		db.DB.Exec(
			`INSERT INTO price_history (item_id, price) VALUES (?, ?)`,
			it.id, result.Price,
		)
		db.DB.Exec(
			`UPDATE items SET current_price=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
			result.Price, it.id,
		)

		log.Printf("[checker] %s: old=$%.2f new=$%.2f", it.name, it.currentPrice, result.Price)

		// send alert for any meaningful price change (drop or increase > $0.50)
		diff := result.Price - it.currentPrice
		if diff > 0.50 || diff < -0.50 {
			log.Printf("[checker] price change detected for %s ($%.2f), sending email", it.name, diff)
			if err := email.SendPriceAlert(it.name, it.url, it.currentPrice, result.Price); err != nil {
				log.Printf("[checker] failed to send email: %v", err)
			} else {
				log.Printf("[checker] alert sent for %s", it.name)
			}
		}
	}

	log.Printf("[checker] done checking %d items", len(items))
}

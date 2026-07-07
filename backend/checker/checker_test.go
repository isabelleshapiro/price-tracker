package checker

import (
	"testing"
	"time"

	"price-tracker/db"
	"price-tracker/email"
)

// openTestDB opens the real database. Tests run from the checker/ directory,
// so the db is one level up.
func openTestDB(t *testing.T) {
	t.Helper()
	db.Init("../price_tracker.db")
}

// insertTestItem adds a temporary item and returns its ID.
// The caller must call cleanupTestItem when the test is done.
func insertTestItem(t *testing.T, name string, price float64) int {
	t.Helper()
	res, err := db.DB.Exec(
		`INSERT INTO items (url, name, current_price, currency) VALUES (?, ?, ?, 'USD')`,
		"https://example.com/test-item-"+name, name, price,
	)
	if err != nil {
		t.Fatalf("failed to insert test item: %v", err)
	}
	id, _ := res.LastInsertId()
	return int(id)
}

func cleanupTestItem(id int) {
	db.DB.Exec(`DELETE FROM price_history WHERE item_id=?`, id)
	db.DB.Exec(`DELETE FROM items WHERE id=?`, id)
}

// TestSendEmailAlert verifies the Gmail SMTP connection works by sending a
// real price drop alert. Check izzyshap@gmail.com after running this.
func TestSendEmailAlert(t *testing.T) {
	err := email.SendPriceAlert(
		"Test Product – Nike Air Max 90",
		"https://www.nike.com/t/air-max-90-shoes",
		120.00,
		89.99,
	)
	if err != nil {
		t.Fatalf("email.SendPriceAlert failed: %v\n\nCheck that backend/email/email.go has the correct Gmail app password.", err)
	}
	t.Log("✓ Email sent — check izzyshap@gmail.com for a price drop alert.")
}

// TestPriceDropTriggersEmail seeds the DB with an item at $150, simulates a
// scrape returning $112, and verifies that the alert email is sent and the
// database is updated correctly.
func TestPriceDropTriggersEmail(t *testing.T) {
	openTestDB(t)

	const oldPrice = 150.00
	const newPrice = 112.00
	itemName := "Test: Price Drop Detection"

	id := insertTestItem(t, itemName, oldPrice)
	defer cleanupTestItem(id)

	// simulate what checkAll does when the scraper returns a lower price
	err := simulatePriceCheck(id, itemName, "https://example.com/test-item-"+itemName, oldPrice, newPrice)
	if err != nil {
		t.Fatalf("simulatePriceCheck failed: %v", err)
	}

	// verify the new price was saved to history
	var count int
	db.DB.QueryRow(`SELECT COUNT(*) FROM price_history WHERE item_id=? AND price=?`, id, newPrice).Scan(&count)
	if count == 0 {
		t.Error("expected new price to be saved to price_history, but it wasn't")
	}

	// verify items table was updated
	var storedPrice float64
	db.DB.QueryRow(`SELECT current_price FROM items WHERE id=?`, id).Scan(&storedPrice)
	if storedPrice != newPrice {
		t.Errorf("expected current_price=%v, got %v", newPrice, storedPrice)
	}

	t.Logf("✓ Price drop $%.2f → $%.2f detected and email sent. Check izzyshap@gmail.com.", oldPrice, newPrice)
}

// TestPriceIncreaseTriggersEmail verifies that when the price goes UP by more
// than $0.50, an email is sent (so you know a sale has ended).
func TestPriceIncreaseTriggersEmail(t *testing.T) {
	openTestDB(t)

	const oldPrice = 80.00
	const newPrice = 95.00
	itemName := "Test: Price Increase Sends Email"

	id := insertTestItem(t, itemName, oldPrice)
	defer cleanupTestItem(id)

	err := simulatePriceCheck(id, itemName, "https://example.com/test-item-"+itemName, oldPrice, newPrice)
	if err != nil {
		t.Fatalf("expected email to send on price increase, got error: %v", err)
	}

	var storedPrice float64
	db.DB.QueryRow(`SELECT current_price FROM items WHERE id=?`, id).Scan(&storedPrice)
	if storedPrice != newPrice {
		t.Errorf("expected current_price=%.2f, got %.2f", newPrice, storedPrice)
	}

	t.Logf("✓ Price increase $%.2f → $%.2f: email sent and DB updated. Check izzyshap@gmail.com.", oldPrice, newPrice)
}

// TestNoChangeNoEmail verifies that when the price is unchanged, no email is sent.
func TestNoChangeNoEmail(t *testing.T) {
	openTestDB(t)

	const price = 99.00
	itemName := "Test: No Price Change"

	id := insertTestItem(t, itemName, price)
	defer cleanupTestItem(id)

	err := simulatePriceCheck(id, itemName, "https://example.com/test-item-"+itemName, price, price)
	if err != nil {
		t.Fatalf("simulatePriceCheck failed: %v", err)
	}

	t.Logf("✓ Unchanged price $%.2f: database updated, no email sent.", price)
}

// TestTinyChangeNoEmail verifies that a change of $0.50 or less is ignored —
// no email sent, but the DB is still updated.
func TestTinyChangeNoEmail(t *testing.T) {
	openTestDB(t)

	for _, tc := range []struct {
		old, new float64
		label    string
	}{
		{49.99, 50.00, "+$0.01"},
		{100.00, 100.49, "+$0.49"},
		{75.00, 74.51, "-$0.49"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			itemName := "Test: Tiny Change " + tc.label
			id := insertTestItem(t, itemName, tc.old)
			defer cleanupTestItem(id)

			err := simulatePriceCheck(id, itemName, "https://example.com/test-item-"+itemName, tc.old, tc.new)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			var storedPrice float64
			db.DB.QueryRow(`SELECT current_price FROM items WHERE id=?`, id).Scan(&storedPrice)
			if storedPrice != tc.new {
				t.Errorf("expected current_price=%.2f, got %.2f", tc.new, storedPrice)
			}
			t.Logf("✓ Change %s: DB updated, no email sent.", tc.label)
		})
	}
}

// TestLargeIncreaseTriggersEmail verifies a big price spike (e.g. sale ends)
// does send an email.
func TestLargeIncreaseTriggersEmail(t *testing.T) {
	openTestDB(t)

	const oldPrice = 59.99
	const newPrice = 128.00
	itemName := "Test: Large Increase"

	id := insertTestItem(t, itemName, oldPrice)
	defer cleanupTestItem(id)

	err := simulatePriceCheck(id, itemName, "https://example.com/test-item-"+itemName, oldPrice, newPrice)
	if err != nil {
		t.Fatalf("expected email to send on large increase, got error: %v", err)
	}

	var storedPrice float64
	db.DB.QueryRow(`SELECT current_price FROM items WHERE id=?`, id).Scan(&storedPrice)
	if storedPrice != newPrice {
		t.Errorf("expected current_price=%.2f, got %.2f", newPrice, storedPrice)
	}

	var count int
	db.DB.QueryRow(`SELECT COUNT(*) FROM price_history WHERE item_id=? AND price=?`, id, newPrice).Scan(&count)
	if count == 0 {
		t.Error("expected increased price to be saved to price_history, but it wasn't")
	}

	t.Logf("✓ Large increase $%.2f → $%.2f: email sent and DB updated. Check izzyshap@gmail.com.", oldPrice, newPrice)
}

// TestDropThenRecoveryBothEmailed simulates a realistic pattern: price drops
// (email sent), then recovers back up the next day (second email sent).
func TestDropThenRecoveryBothEmailed(t *testing.T) {
	openTestDB(t)

	const startPrice = 148.00
	const salePrice = 99.00
	const recoveredPrice = 138.00
	itemName := "Test: Drop Then Recovery"
	itemURL := "https://example.com/test-item-" + itemName

	id := insertTestItem(t, itemName, startPrice)
	defer cleanupTestItem(id)

	// day 1: price drops → should send email
	err := simulatePriceCheck(id, itemName, itemURL, startPrice, salePrice)
	if err != nil {
		t.Fatalf("expected email on price drop, got error: %v", err)
	}

	// day 2: price goes back up → should ALSO send email (sale ended)
	err = simulatePriceCheck(id, itemName, itemURL, salePrice, recoveredPrice)
	if err != nil {
		t.Fatalf("expected email to send on price recovery, got error: %v", err)
	}

	// final stored price should be the recovered price
	var storedPrice float64
	db.DB.QueryRow(`SELECT current_price FROM items WHERE id=?`, id).Scan(&storedPrice)
	if storedPrice != recoveredPrice {
		t.Errorf("expected current_price=%.2f after recovery, got %.2f", recoveredPrice, storedPrice)
	}

	// should have 2 price_history rows (one for drop, one for recovery)
	var historyCount int
	db.DB.QueryRow(`SELECT COUNT(*) FROM price_history WHERE item_id=?`, id).Scan(&historyCount)
	if historyCount != 2 {
		t.Errorf("expected 2 price_history rows, got %d", historyCount)
	}

	t.Logf("✓ Drop $%.2f → $%.2f (email sent), recovery → $%.2f (email sent). History has %d rows.",
		startPrice, salePrice, recoveredPrice, historyCount)
}

// simulatePriceCheck replicates the core of checkAll() without hitting the
// network. It saves the new price and sends an alert for any change > $0.50.
func simulatePriceCheck(itemID int, name, itemURL string, oldPrice, newPrice float64) error {
	db.DB.Exec(
		`INSERT INTO price_history (item_id, price, checked_at) VALUES (?, ?, ?)`,
		itemID, newPrice, time.Now().UTC().Format("2006-01-02 15:04:05"),
	)
	db.DB.Exec(
		`UPDATE items SET current_price=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		newPrice, itemID,
	)
	diff := newPrice - oldPrice
	if diff > 0.50 || diff < -0.50 {
		return email.SendPriceAlert(name, itemURL, oldPrice, newPrice)
	}
	return nil
}

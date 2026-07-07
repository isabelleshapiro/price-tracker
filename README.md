# Price Tracker

A personal price tracker that monitors product listings from arbitrary URLs and emails you when prices drop.

## Tech Stack

- **Backend**: Go, SQLite
- **Frontend**: React + Vite + Tailwind CSS
- **Scraping**: Shopify JSON API, `bogdanfinn/tls-client` (Chrome TLS fingerprinting), Scrapfly API
- **Email**: Gmail SMTP

---

## How It Works

- Paste any product URL into the UI and the backend scrapes the price and saves it to a SQLite database
- Every day at 9am, the backend re-scrapes every tracked item in the background and saves the new price to price history
- If a price drops, you get an email at izzyshap@gmail.com with the old price, new price, and a link to the item
- The backend runs automatically on login via macOS launchd — no terminal needs to be open

### Scraping Strategy

The scraper tries extractors in order of speed and reliability:

1. **Shopify JSON API** — for Shopify stores (Aritzia, Ori London, etc.), fetches `/products/[handle].json` directly. Fast and free.
2. **tls-client + JSON-LD** — mimics Chrome's TLS fingerprint to bypass basic bot detection, then extracts schema.org structured data from the page HTML. Works on most major retailers.
3. **Scrapfly API** — fallback for sites with aggressive bot protection (eBay/Akamai, Abercrombie, etc.) or JavaScript-rendered prices. Uses the free tier (1,000 credits/month).

---

## Setup

### Prerequisites

- Go 1.26+
- Node.js 22.12+
- A Scrapfly API key (free at scrapfly.io)
- A Gmail App Password (see below)

### Sensitive Files (gitignored)

Two files contain secrets and are not committed to git. You must create them manually:

**`backend/scraper/keys.go`**
```go
package scraper

const scrapflyAPIKey = "your-scrapfly-key-here"
```

**`backend/email/email.go`**
```go
package email

import (
    "fmt"
    "net/smtp"
)

const (
    smtpHost = "smtp.gmail.com"
    smtpPort = "587"
    from     = "your-gmail@gmail.com"
    to       = "your-gmail@gmail.com"
    appPass  = "your-16-char-app-password"
)

func SendPriceAlert(itemName, itemURL string, oldPrice, newPrice float64) error {
    subject := fmt.Sprintf("Price drop: %s", itemName)
    body := fmt.Sprintf(
        "Good news! The price of %s has dropped.\n\n"+
            "Old price: $%.2f\n"+
            "New price: $%.2f\n"+
            "Savings:   $%.2f (%.0f%% off)\n\n"+
            "View item: %s",
        itemName, oldPrice, newPrice, oldPrice-newPrice,
        (1-newPrice/oldPrice)*100, itemURL,
    )
    msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", from, to, subject, body)
    auth := smtp.PlainAuth("", from, appPass, smtpHost)
    return smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, []byte(msg))
}
```

### Gmail App Password

App Passwords only work if 2-Step Verification is enabled on your Google account.

1. Go to **myaccount.google.com**
2. Click **Security** in the left sidebar
3. Make sure **2-Step Verification** is turned on
4. Search for **"App passwords"** in the search bar at the top of the page
5. Type `price-tracker` in the App name field and click **Create**
6. Copy the 16-character password shown — you'll only see it once
7. Paste it (without spaces) as `appPass` in `backend/email/email.go`

### Building the Backend

```bash
cd backend
go build -o price-tracker-backend .
```

### Running the Background Service (macOS launchd)

The launchd plist at `~/Library/LaunchAgents/com.pricetracker.backend.plist` starts the backend automatically on login and restarts it if it crashes.

To load it (first time setup or after changing the plist):
```bash
launchctl load ~/Library/LaunchAgents/com.pricetracker.backend.plist
```

To stop the service:
```bash
launchctl unload ~/Library/LaunchAgents/com.pricetracker.backend.plist
```

To restart the service:
```bash
launchctl kickstart -k gui/$(id -u)/com.pricetracker.backend
```

To check if it's running:
```bash
launchctl list | grep pricetracker
```

Logs are written to `backend/backend.log`.

> **Important**: After rebuilding the binary (`go build`), restart the service so launchd picks up the new binary.

### Running the Frontend

The frontend only needs to be running when you want to use the UI. Price checking happens in the background regardless.

```bash
cd frontend
source ~/.nvm/nvm.sh && nvm use 22
npm run dev
```

Then open **http://localhost:5173** in your browser.

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/items` | Add a new item to track. Body: `{"url": "..."}` |
| `GET` | `/api/items` | Get all tracked items |
| `GET` | `/api/items/{id}/history` | Get price history for an item |
| `DELETE` | `/api/items/{id}` | Stop tracking an item |

---

## Project Structure

```
price-tracker/
├── backend/
│   ├── main.go               # HTTP server + starts background checker
│   ├── price-tracker-backend # compiled binary (gitignored)
│   ├── price_tracker.db      # SQLite database (gitignored)
│   ├── backend.log           # runtime logs
│   ├── checker/
│   │   └── checker.go        # daily price check loop + email alerts
│   ├── db/
│   │   └── db.go             # SQLite setup and table definitions
│   ├── email/
│   │   └── email.go          # Gmail SMTP (gitignored — contains app password)
│   ├── handlers/
│   │   └── handlers.go       # API request handlers
│   └── scraper/
│       ├── scraper.go        # price extraction logic
│       └── keys.go           # Scrapfly API key (gitignored)
└── frontend/
    └── src/
        ├── App.jsx           # main UI
        └── index.css         # Tailwind
```

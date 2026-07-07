package scraper

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/url"
	"regexp"
	"strings"

	fhttp "github.com/bogdanfinn/fhttp"
	tlsclient "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

type ScrapeResult struct {
	Name     string
	Price    float64
	Currency string
}

// newTLSClient returns an HTTP client that mimics Chrome's exact TLS fingerprint,
// bypassing Cloudflare's passive TLS-based bot detection.
func newTLSClient() (tlsclient.HttpClient, error) {
	return tlsclient.NewHttpClient(
		tlsclient.NewNoopLogger(),
		tlsclient.WithClientProfile(profiles.Chrome_124),
		tlsclient.WithNotFollowRedirects(),
		tlsclient.WithTimeoutSeconds(15),
	)
}

var browserHeaders = map[string]string{
	"User-Agent":                "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
	"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8",
	"Accept-Language":           "en-US,en;q=0.9",
	"Accept-Encoding":           "gzip, deflate, br",
	"sec-ch-ua":                 `"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`,
	"sec-ch-ua-mobile":          "?0",
	"sec-ch-ua-platform":        `"macOS"`,
	"sec-fetch-dest":            "document",
	"sec-fetch-mode":            "navigate",
	"sec-fetch-site":            "none",
	"sec-fetch-user":            "?1",
	"upgrade-insecure-requests": "1",
}

// Scrape tries extractors in order of reliability and speed:
//  1. Shopify JSON API — fast, structured, no browser needed
//  2. Amazon HTML parser — Amazon-specific plain HTTP
//  3. JSON-LD — standard structured data via plain HTTP, works on most retailers
//  4. Scrapfly — managed scraping API that handles Akamai, Cloudflare JS challenges,
//     and JavaScript rendering for anything that fails the above steps
func Scrape(rawURL string) (*ScrapeResult, error) {
	if isShopify(rawURL) {
		log.Println("[scraper] trying Shopify JSON API")
		result, err := scrapeShopify(rawURL)
		if err != nil {
			log.Printf("[scraper] Shopify failed: %v", err)
		} else {
			log.Println("[scraper] Shopify succeeded")
			return result, nil
		}
	}

	if isAmazon(rawURL) {
		log.Println("[scraper] trying Amazon HTML parser")
		result, err := scrapeAmazon(rawURL)
		if err != nil {
			log.Printf("[scraper] Amazon failed: %v, falling back to Scrapfly", err)
		} else {
			return result, nil
		}
	}

	log.Println("[scraper] trying JSON-LD plain HTTP")
	result, err := scrapeJSONLD(rawURL)
	if err != nil {
		log.Printf("[scraper] JSON-LD failed: %v", err)
	} else {
		log.Println("[scraper] JSON-LD succeeded")
		return result, nil
	}

	log.Println("[scraper] falling back to Scrapfly")
	return scrapeScrapfly(rawURL)
}

// ── Shopify ──────────────────────────────────────────────────────────────────

// isShopify checks whether the URL looks like a Shopify product page.
// Shopify stores always use the path pattern /products/[handle].
func isShopify(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	return strings.Contains(u.Path, "/products/")
}

// scrapeShopify calls Shopify's public product JSON endpoint.
// Every Shopify store exposes /products/[handle].json with full pricing data.
func scrapeShopify(rawURL string) (*ScrapeResult, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	// strip query string and append .json
	u.RawQuery = ""
	u.Fragment = ""
	// remove trailing slash so .json appends cleanly
	jsonURL := strings.TrimRight(u.String(), "/") + ".json"

	body, err := httpGet(jsonURL)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Product struct {
			Title    string `json:"title"`
			Variants []struct {
				Price string `json:"price"`
			} `json:"variants"`
		} `json:"product"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("not a Shopify JSON response")
	}
	if len(resp.Product.Variants) == 0 {
		return nil, fmt.Errorf("no variants found")
	}

	price, ok := parsePrice(resp.Product.Variants[0].Price)
	if !ok {
		return nil, fmt.Errorf("could not parse Shopify price")
	}

	return &ScrapeResult{
		Name:     resp.Product.Title,
		Price:    price,
		Currency: "USD",
	}, nil
}

// ── Amazon ───────────────────────────────────────────────────────────────────

func isAmazon(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	return strings.Contains(u.Host, "amazon.")
}

// scrapeAmazon fetches the Amazon product page HTML and looks for price and
// title using Amazon-specific patterns. Amazon embeds prices in the HTML even
// without JavaScript, so a plain HTTP GET with good headers usually works.
func scrapeAmazon(rawURL string) (*ScrapeResult, error) {
	body, err := httpGet(rawURL)
	if err != nil {
		return nil, err
	}
	html := string(body)

	// Amazon puts the title in <span id="productTitle">
	title := extractRegex(html, `id="productTitle"[^>]*>\s*([^<]{3,200})\s*<`)

	// Amazon price is split across two spans: whole and fractional parts
	whole := extractRegex(html, `class="a-price-whole">(\d+)`)
	frac := extractRegex(html, `class="a-price-fraction">(\d+)`)

	if whole == "" {
		// fallback: look for a plain price string near "a-price"
		priceStr := extractRegex(html, `class="a-offscreen">\$([0-9,.]+)<`)
		if priceStr == "" {
			return nil, fmt.Errorf("could not find price on Amazon page — the item may be unavailable or require login")
		}
		price, ok := parsePrice("$" + priceStr)
		if !ok {
			return nil, fmt.Errorf("could not parse Amazon price")
		}
		return &ScrapeResult{Name: strings.TrimSpace(title), Price: price, Currency: "USD"}, nil
	}

	if frac == "" {
		frac = "00"
	}
	price, ok := parsePrice(fmt.Sprintf("$%s.%s", whole, frac))
	if !ok {
		return nil, fmt.Errorf("could not parse Amazon price")
	}

	return &ScrapeResult{
		Name:     strings.TrimSpace(title),
		Price:    price,
		Currency: "USD",
	}, nil
}

// ── JSON-LD (works on most major retailers) ───────────────────────────────────

// scrapeJSONLD fetches the page with a plain HTTP request and looks for
// schema.org JSON-LD structured data. Most retailers (Nordstrom, Aritzia,
// Lululemon, Nike, ASOS, etc.) embed this so Google can show prices in search.
func scrapeJSONLD(rawURL string) (*ScrapeResult, error) {
	body, err := httpGet(rawURL)
	if err != nil {
		return nil, err
	}
	html := string(body)

	// extract all <script type="application/ld+json"> blocks
	re := regexp.MustCompile(`(?i)<script[^>]+type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)
	matches := re.FindAllStringSubmatch(html, -1)

	for _, m := range matches {
		result, err := parseProductJSONLD(m[1])
		if err == nil {
			return result, nil
		}
	}

	// also try itemprop="price" meta tag as a lighter fallback
	priceStr := extractRegex(html, `itemprop="price"[^>]*content="([^"]+)"`)
	if priceStr == "" {
		priceStr = extractRegex(html, `itemprop="price"[^>]*>([^<]+)<`)
	}
	name := extractRegex(html, `itemprop="name"[^>]*>([^<]+)<`)

	price, ok := parsePrice(priceStr)
	if !ok {
		return nil, fmt.Errorf("no JSON-LD or itemprop price found")
	}

	return &ScrapeResult{Name: strings.TrimSpace(name), Price: price, Currency: "USD"}, nil
}

// parseProductJSONLD parses a single JSON-LD block and extracts product name
// and price. Handles both single Offer and array of Offers.
func parseProductJSONLD(raw string) (*ScrapeResult, error) {
	var data map[string]json.RawMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &data); err != nil {
		return nil, err
	}

	// accept Product and ProductGroup (used by e.g. Lululemon)
	var typ string
	if t, ok := data["@type"]; ok {
		json.Unmarshal(t, &typ)
	}
	if !strings.EqualFold(typ, "product") && !strings.EqualFold(typ, "productgroup") {
		return nil, fmt.Errorf("not a Product JSON-LD block")
	}

	var name string
	if n, ok := data["name"]; ok {
		json.Unmarshal(n, &name)
	}

	// Lululemon and similar use ProductGroup with hasVariant containing nested Products
	if hasVariantRaw, ok := data["hasVariant"]; ok {
		var variants []map[string]json.RawMessage
		if err := json.Unmarshal(hasVariantRaw, &variants); err == nil {
			for _, v := range variants {
				offersRaw, ok := v["offers"]
				if !ok {
					continue
				}
				type offer struct {
					Price         interface{} `json:"price"`
					PriceCurrency string      `json:"priceCurrency"`
				}
				var single offer
				if err := json.Unmarshal(offersRaw, &single); err == nil && single.Price != nil {
					var priceStr string
					switch val := single.Price.(type) {
					case float64:
						priceStr = fmt.Sprintf("%f", val)
					case string:
						priceStr = val
					}
					if price, ok := parsePrice(priceStr); ok {
						currency := single.PriceCurrency
						if currency == "" {
							currency = "USD"
						}
						return &ScrapeResult{Name: name, Price: price, Currency: currency}, nil
					}
				}
				var many []offer
				if err := json.Unmarshal(offersRaw, &many); err == nil {
					for _, o := range many {
						var priceStr string
						switch val := o.Price.(type) {
						case float64:
							priceStr = fmt.Sprintf("%f", val)
						case string:
							priceStr = val
						}
						if price, ok := parsePrice(priceStr); ok {
							currency := o.PriceCurrency
							if currency == "" {
								currency = "USD"
							}
							return &ScrapeResult{Name: name, Price: price, Currency: currency}, nil
						}
					}
				}
			}
		}
	}

	offersRaw, ok := data["offers"]
	if !ok {
		return nil, fmt.Errorf("no offers in JSON-LD")
	}

	// offers can be a single object or an array
	type offer struct {
		Price         interface{} `json:"price"`
		PriceCurrency string      `json:"priceCurrency"`
	}

	tryOffer := func(o offer) (*ScrapeResult, error) {
		var priceStr string
		switch v := o.Price.(type) {
		case float64:
			priceStr = fmt.Sprintf("%f", v)
		case string:
			priceStr = v
		default:
			return nil, fmt.Errorf("unexpected price type")
		}
		price, ok := parsePrice(priceStr)
		if !ok {
			return nil, fmt.Errorf("could not parse price")
		}
		currency := o.PriceCurrency
		if currency == "" {
			currency = "USD"
		}
		return &ScrapeResult{Name: name, Price: price, Currency: currency}, nil
	}

	// try single offer first
	var single offer
	if err := json.Unmarshal(offersRaw, &single); err == nil && single.Price != nil {
		return tryOffer(single)
	}

	// try array of offers
	var many []offer
	if err := json.Unmarshal(offersRaw, &many); err == nil {
		for _, o := range many {
			if r, err := tryOffer(o); err == nil {
				return r, nil
			}
		}
	}

	return nil, fmt.Errorf("could not extract price from JSON-LD offers")
}

// ── Scrapfly fallback ─────────────────────────────────────────────────────────

// scrapeScrapfly sends the URL to Scrapfly's API. It first tries with just
// asp=true (5 credits) — enough for eBay and Lululemon where the price is
// server-rendered but bot-protected. If no price is found it retries with
// render_js=true (10 credits) for sites like Abercrombie where the price is
// injected by JavaScript after load.
func scrapeScrapfly(rawURL string) (*ScrapeResult, error) {
	if scrapflyAPIKey == "" {
		return nil, fmt.Errorf("SCRAPFLY_API_KEY not set")
	}

	result, err := scrapflyFetch(rawURL, false)
	if err == nil {
		return result, nil
	}
	log.Printf("[scraper] scrapfly asp-only failed (%v), retrying with render_js", err)
	return scrapflyFetch(rawURL, true)
}

func scrapflyFetch(rawURL string, renderJS bool) (*ScrapeResult, error) {
	jsParam := ""
	if renderJS {
		jsParam = "&render_js=true"
	}
	apiURL := fmt.Sprintf(
		"https://api.scrapfly.io/scrape?key=%s&url=%s&asp=true%s&country=us",
		scrapflyAPIKey,
		url.QueryEscape(rawURL),
		jsParam,
	)

	// Scrapfly with render_js=true can take up to 30s, so use a longer timeout
	client, err := tlsclient.NewHttpClient(
		tlsclient.NewNoopLogger(),
		tlsclient.WithClientProfile(profiles.Chrome_124),
		tlsclient.WithTimeoutSeconds(60),
	)
	if err != nil {
		return nil, err
	}
	req, err := fhttp.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scrapfly request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Scrapfly wraps the scraped HTML in a JSON envelope
	var envelope struct {
		Result struct {
			Content    string `json:"content"`
			StatusCode int    `json:"status_code"`
		} `json:"result"`
		Error string `json:"error_string"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("scrapfly response parse error: %w", err)
	}
	if envelope.Error != "" {
		return nil, fmt.Errorf("scrapfly error: %s", envelope.Error)
	}
	if envelope.Result.StatusCode >= 400 {
		return nil, fmt.Errorf("scrapfly got HTTP %d from target", envelope.Result.StatusCode)
	}

	html := envelope.Result.Content

	// debug: log JSON-LD blocks and a snippet of the HTML
	re := regexp.MustCompile(`(?i)<script[^>]+type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)
	matches := re.FindAllStringSubmatch(html, -1)
	log.Printf("[scraper] scrapfly: found %d JSON-LD blocks", len(matches))
	for i, m := range matches {
		log.Printf("[scraper] scrapfly JSON-LD block %d: %.2000s", i, m[1])
		if result, err := parseProductJSONLD(m[1]); err == nil {
			return result, nil
		}
	}
	snippet := html
	if len(snippet) > 3000 {
		snippet = snippet[:3000]
	}
	log.Printf("[scraper] scrapfly HTML snippet:\n%s", snippet)

	// try itemprop
	priceStr := extractRegex(html, `itemprop="price"[^>]*content="([^"]+)"`)
	if priceStr == "" {
		priceStr = extractRegex(html, `itemprop="price"[^>]*>([^<]+)<`)
	}
	name := extractRegex(html, `itemprop="name"[^>]*>([^<]+)<`)

	if p, ok := parsePrice(priceStr); ok {
		return &ScrapeResult{Name: strings.TrimSpace(name), Price: p, Currency: "USD"}, nil
	}

	// try inline JS price objects — many retailers (e.g. Abercrombie) embed
	// structured price data in <script> tags as offerPrice/listPrice fields
	inlinePriceFmt := extractRegex(html, `"offerPriceFmt"\s*:\s*"(\$[\d.]+)"`)
	if inlinePriceFmt == "" {
		inlinePriceFmt = extractRegex(html, `"offerPrice"\s*:\s*(\d+(?:\.\d+)?)`)
	}
	inlineName := extractRegex(html, `"@type"\s*:\s*"Product"[^}]*"name"\s*:\s*"([^"]+)"`)

	if p, ok := parsePrice(inlinePriceFmt); ok {
		log.Printf("[scraper] scrapfly: found price via inline JS: %s", inlinePriceFmt)
		return &ScrapeResult{Name: strings.TrimSpace(inlineName), Price: p, Currency: "USD"}, nil
	}

	return nil, fmt.Errorf("scrapfly: could not find price in rendered page")
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func httpGet(rawURL string) ([]byte, error) {
	client, err := newTLSClient()
	if err != nil {
		return nil, fmt.Errorf("tls-client init: %w", err)
	}

	req, err := fhttp.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range browserHeaders {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, rawURL)
	}
	return io.ReadAll(resp.Body)
}

func extractRegex(s, pattern string) string {
	re := regexp.MustCompile(pattern)
	m := re.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

var pricePattern = regexp.MustCompile(`[\$£€¥]?\s*(\d{1,6}(?:[.,]\d{1,2})?)`)

func parsePrice(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	m := pricePattern.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	numStr := strings.ReplaceAll(m[1], ",", "")
	var price float64
	_, err := fmt.Sscanf(numStr, "%f", &price)
	if err != nil || price <= 0 {
		return 0, false
	}
	return price, true
}

func cleanTitle(title string) string {
	re := regexp.MustCompile(`\s*[\|\-–]\s*[^|\-–]+$`)
	return strings.TrimSpace(re.ReplaceAllString(title, ""))
}

package shopb

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/codercollo/cicada/internal/adapter"
)

const Slug = "shopb"

var (
	amountRe   = regexp.MustCompile(`class="amount"[^>]*>([^<]+)<`)
	currencyRe = regexp.MustCompile(`data-currency="([A-Za-z]{3})"`)
	stockRe    = regexp.MustCompile(`data-in-stock="(true|false)"`)
	titleRe    = regexp.MustCompile(`<h1[^>]*class="product-title"[^>]*>([^<]+)</h1>`)
)

type Adapter struct{}

func New() *Adapter {
	return &Adapter{}
}

func (a *Adapter) Slug() string {
	return Slug
}

func (a *Adapter) Parse(_ context.Context, rawURL string, body []byte) (adapter.Product, error) {
	html := string(body)

	titleMatch := titleRe.FindStringSubmatch(html)
	if len(titleMatch) < 2 {
		return adapter.Product{}, fmt.Errorf("shopb: missing product title")
	}
	name := strings.TrimSpace(titleMatch[1])

	amountMatch := amountRe.FindStringSubmatch(html)
	if len(amountMatch) < 2 {
		return adapter.Product{}, fmt.Errorf("shopb: missing price amount")
	}
	cleaned := strings.ReplaceAll(strings.TrimSpace(amountMatch[1]), ",", "")
	val, err := strconv.ParseFloat(cleaned, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
		return adapter.Product{}, fmt.Errorf("shopb: invalid price %q", amountMatch[1])
	}
	priceMinor := int64(math.Round(val * 100))

	currency := "USD"
	if curMatch := currencyRe.FindStringSubmatch(html); len(curMatch) >= 2 {
		currency = strings.ToUpper(curMatch[1])
	}

	inStock := false
	if stockMatch := stockRe.FindStringSubmatch(html); len(stockMatch) >= 2 {
		inStock = stockMatch[1] == "true"
	}

	price := priceMinor
	return adapter.Product{
		Name:       name,
		PriceMinor: &price,
		Currency:   currency,
		InStock:    inStock,
	}, nil
}

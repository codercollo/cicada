package shopc

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/codercollo/cicada/internal/adapter"
)

const Slug = "shopc"

var (
	priceMinorRe = regexp.MustCompile(`class="price-minor"[^>]*>([0-9]+)<`)
	currencyRe   = regexp.MustCompile(`data-currency="([A-Za-z]{3})"`)
	availableRe  = regexp.MustCompile(`data-available="(true|false)"`)
	nameRe       = regexp.MustCompile(`<h1[^>]*class="item-name"[^>]*>([^<]+)</h1>`)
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

	nameMatch := nameRe.FindStringSubmatch(html)
	if len(nameMatch) < 2 {
		return adapter.Product{}, fmt.Errorf("shopc: missing item name")
	}
	name := strings.TrimSpace(nameMatch[1])

	priceMatch := priceMinorRe.FindStringSubmatch(html)
	if len(priceMatch) < 2 {
		return adapter.Product{}, fmt.Errorf("shopc: missing price-minor")
	}
	priceMinor, err := strconv.ParseInt(priceMatch[1], 10, 64)
	if err != nil {
		return adapter.Product{}, fmt.Errorf("shopc: invalid price-minor %q: %w", priceMatch[1], err)
	}

	currency := "USD"
	if curMatch := currencyRe.FindStringSubmatch(html); len(curMatch) >= 2 {
		currency = strings.ToUpper(curMatch[1])
	}

	inStock := false
	if availMatch := availableRe.FindStringSubmatch(html); len(availMatch) >= 2 {
		inStock = availMatch[1] == "true"
	}

	price := priceMinor
	return adapter.Product{
		Name:       name,
		PriceMinor: &price,
		Currency:   currency,
		InStock:    inStock,
	}, nil
}

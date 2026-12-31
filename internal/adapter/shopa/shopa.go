package shopa

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/codercollo/cicada/internal/adapter"
)

const Hostname = "shopa.example.com"

var (
	titleRe    = regexp.MustCompile(`(?is)<h1[^>]*class="[^"]*product-title[^"]*"[^>]*>(.*?)</h1>`)
	priceMinor = regexp.MustCompile(`data-price-minor="(\d+)"`)
	currencyRe = regexp.MustCompile(`data-currency="([A-Z]{3})"`)
	stockRe    = regexp.MustCompile(`data-in-stock="(true|false)"`)
	linkRe     = regexp.MustCompile(`(?is)<a[^>]+href="([^"]+)"`)
	tagRe      = regexp.MustCompile(`<[^>]+>`)
)

type Adapter struct{}

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Key() string { return "shopa" }

func (a *Adapter) Normalize(rawURL string) (string, error) {
	return adapter.StripTrackingParams(rawURL, Hostname)
}

func (a *Adapter) ParseProduct(body []byte) (adapter.Product, error) {
	s := string(bytes.TrimSpace(body))
	if s == "" {
		return adapter.Product{}, errors.New("empty product body")
	}

	tm := titleRe.FindStringSubmatch(s)
	if len(tm) < 2 {
		return adapter.Product{}, errors.New("missing product title")
	}
	name := strings.TrimSpace(tagRe.ReplaceAllString(tm[1], ""))
	if name == "" {
		return adapter.Product{}, errors.New("blank product title")
	}

	curr := "USD"
	if cm := currencyRe.FindStringSubmatch(s); len(cm) == 2 {
		curr = cm[1]
	}

	var price *int64
	if pm := priceMinor.FindStringSubmatch(s); len(pm) == 2 {
		v, err := strconv.ParseInt(pm[1], 10, 64)
		if err != nil {
			return adapter.Product{}, fmt.Errorf("parse price minor: %w", err)
		}
		price = &v
	}

	inStock := false
	if sm := stockRe.FindStringSubmatch(s); len(sm) == 2 {
		inStock = sm[1] == "true"
	}

	return adapter.Product{
		Name:       name,
		PriceMinor: price,
		Currency:   curr,
		InStock:    inStock,
	}, nil
}

func (a *Adapter) ParseCategory(body []byte) ([]string, string, error) {
	matches := linkRe.FindAllStringSubmatch(string(body), -1)
	seen := make(map[string]struct{}, len(matches))
	var links []string
	var next string

	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		href := strings.TrimSpace(m[1])
		if href == "" {
			continue
		}
		if strings.HasPrefix(href, "/") {
			href = "https://" + Hostname + href
		}
		norm, err := a.Normalize(href)
		if err != nil {
			continue
		}
		u, err := url.Parse(norm)
		if err != nil {
			continue
		}
		if u.Query().Get("page") != "" && next == "" {
			next = norm
			continue
		}
		if _, ok := seen[norm]; !ok {
			seen[norm] = struct{}{}
			links = append(links, norm)
		}
	}
	return links, next, nil
}

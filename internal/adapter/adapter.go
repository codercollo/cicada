package adapter

import (
	"context"
	"net/url"
	"strings"
)

type Product struct {
	Name       string
	PriceMinor *int64
	Currency   string
	InStock    bool
}

type Adapter interface {
	Key() string
	Normalize(rawURL string) (string, error)
	ParseProduct(body []byte) (Product, error)
	ParseCategory(body []byte) (links []string, next string, err error)
}

func StripTrackingParams(rawURL string, allowedHost string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", err
	}
	u.Fragment = ""
	if allowedHost != "" && !strings.EqualFold(u.Hostname(), allowedHost) {
		return "", ErrHostMismatch
	}
	q := u.Query()
	for k := range q {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "utm_") || lk == "ref" || lk == "gclid" || lk == "fbclid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func ParseContextCheck(ctx context.Context) error { return ctx.Err() }

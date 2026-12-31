package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

type Request struct {
	URL          string
	ETag         string
	LastModified string
}

type Response struct {
	StatusCode   int
	Body         []byte
	ETag         string
	LastModified string
	RetryAfter   string
	NotModified  bool
}

type Fetcher interface {
	Fetch(ctx context.Context, req Request) (Response, error)
}

type HTTPFetcher struct {
	guard        *Guard
	client       *http.Client
	userAgent    string
	maxBodyBytes int64
	timeout      time.Duration
}

func NewFetcher(guard *Guard, userAgent string, connectTimeout, fetchTimeout time.Duration, maxBodyBytes int64) *HTTPFetcher {
	if connectTimeout <= 0 {
		connectTimeout = 3 * time.Second
	}
	if fetchTimeout <= 0 {
		fetchTimeout = 10 * time.Second
	}
	if maxBodyBytes <= 0 {
		maxBodyBytes = 2 << 20
	}

	dialer := &net.Dialer{Timeout: connectTimeout, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			_, addrs, err := guard.ValidateURL(ctx, "https://"+host+"/")
			if err != nil {
				return nil, err
			}
			target := net.JoinHostPort(addrs[0].String(), port)
			return dialer.DialContext(ctx, network, target)
		},
		TLSHandshakeTimeout:   connectTimeout,
		ResponseHeaderTimeout: fetchTimeout,
		MaxIdleConnsPerHost:   4,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   fetchTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if _, _, err := guard.ValidateURL(req.Context(), req.URL.String()); err != nil {
				return fmt.Errorf("blocked redirect: %w", err)
			}
			return nil
		},
	}

	return &HTTPFetcher{
		guard:        guard,
		client:       client,
		userAgent:    userAgent,
		maxBodyBytes: maxBodyBytes,
		timeout:      fetchTimeout,
	}
}

func (f *HTTPFetcher) Fetch(ctx context.Context, req Request) (Response, error) {
	if _, _, err := f.guard.ValidateURL(ctx, req.URL); err != nil {
		return Response{}, err
	}

	fetchCtx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, req.URL, nil)
	if err != nil {
		return Response{}, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("User-Agent", f.userAgent)
	if req.ETag != "" {
		httpReq.Header.Set("If-None-Match", req.ETag)
	}
	if req.LastModified != "" {
		httpReq.Header.Set("If-Modified-Since", req.LastModified)
	}

	resp, err := f.client.Do(httpReq)
	if err != nil {
		return Response{}, fmt.Errorf("http get: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	out := Response{
		StatusCode:   resp.StatusCode,
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
		RetryAfter:   resp.Header.Get("Retry-After"),
		NotModified:  resp.StatusCode == http.StatusNotModified,
	}
	if out.NotModified {
		return out, nil
	}

	limited := io.LimitReader(resp.Body, f.maxBodyBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return out, fmt.Errorf("read body: %w", err)
	}
	if int64(len(body)) > f.maxBodyBytes {
		return out, fmt.Errorf("body exceeds %d bytes", f.maxBodyBytes)
	}
	out.Body = body
	return out, nil
}

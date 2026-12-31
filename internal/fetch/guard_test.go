package fetch

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuard_ValidateURL(t *testing.T) {
	g := NewGuard([]string{"shopa.example.com"}, 2048)
	g.lookupIP = func(context.Context, string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("127.0.0.1")}, nil
	}

	_, _, err := g.ValidateURL(context.Background(), "https://shopa.example.com/p/1")
	require.ErrorIs(t, err, ErrBlockedIP)

	g.lookupIP = func(context.Context, string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}

	_, _, err = g.ValidateURL(context.Background(), "http://shopa.example.com/p/1")
	require.ErrorIs(t, err, ErrSchemeNotAllowed)

	_, _, err = g.ValidateURL(context.Background(), "https://evil.example.com/p/1")
	require.ErrorIs(t, err, ErrHostNotAllowed)

	u, addrs, err := g.ValidateURL(context.Background(), "https://shopa.example.com/p/1")
	require.NoError(t, err)
	require.Equal(t, "shopa.example.com", u.Hostname())
	require.NotEmpty(t, addrs)
}

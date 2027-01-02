package auth

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

type MTLSConfig struct {
	CertFile   string
	KeyFile    string
	CAFile     string
	ServerName string
	MinVersion uint16
}

func loadCA(caFile string) (*x509.CertPool, error) {
	pemBytes, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("read ca cert: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pemBytes) {
		return nil, fmt.Errorf("parse ca cert %s: invalid PEM", caFile)
	}
	return pool, nil
}

func NewServerTLSConfig(cfg MTLSConfig) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load server keypair: %w", err)
	}
	caPool, err := loadCA(cfg.CAFile)
	if err != nil {
		return nil, err
	}
	minVer := cfg.MinVersion
	if minVer == 0 {
		minVer = tls.VersionTLS13
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    caPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   minVer,
	}, nil
}

func NewClientTLSConfig(cfg MTLSConfig) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load client keypair: %w", err)
	}
	caPool, err := loadCA(cfg.CAFile)
	if err != nil {
		return nil, err
	}
	minVer := cfg.MinVersion
	if minVer == 0 {
		minVer = tls.VersionTLS13
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      caPool,
		ServerName:   cfg.ServerName,
		MinVersion:   minVer,
	}, nil
}

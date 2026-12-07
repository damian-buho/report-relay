// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT

package telemetry

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func newOTLPLogHTTPClient(timeout time.Duration) *http.Client {
	return newOTLPHTTPClient(
		timeout,
		[]string{"OTEL_EXPORTER_OTLP_LOGS_CERTIFICATE", "OTEL_EXPORTER_OTLP_CERTIFICATE"},
		[]string{"OTEL_EXPORTER_OTLP_LOGS_CLIENT_CERTIFICATE", "OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE"},
		[]string{"OTEL_EXPORTER_OTLP_LOGS_CLIENT_KEY", "OTEL_EXPORTER_OTLP_CLIENT_KEY"},
		os.Getenv,
	)
}

func newOTLPMetricHTTPClient(timeout time.Duration) *http.Client {
	return newOTLPHTTPClient(
		timeout,
		[]string{"OTEL_EXPORTER_OTLP_METRICS_CERTIFICATE", "OTEL_EXPORTER_OTLP_CERTIFICATE"},
		[]string{"OTEL_EXPORTER_OTLP_METRICS_CLIENT_CERTIFICATE", "OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE"},
		[]string{"OTEL_EXPORTER_OTLP_METRICS_CLIENT_KEY", "OTEL_EXPORTER_OTLP_CLIENT_KEY"},
		trimmedEnv,
	)
}

func trimmedEnv(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func newOTLPHTTPClient(timeout time.Duration, certificateKeys, clientCertificateKeys, clientKeyKeys []string, readEnv func(string) string) *http.Client {
	rootCAs, certificates, tlsConfigured := loadOTLPTLS(certificateKeys, clientCertificateKeys, clientKeyKeys, readEnv)

	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	if tlsConfigured {
		transport.TLSClientConfig = &tls.Config{}
		if rootCAs != nil {
			transport.TLSClientConfig.RootCAs = rootCAs
		}
		if len(certificates) > 0 {
			transport.TLSClientConfig.Certificates = certificates
		}
	}
	return &http.Client{Timeout: timeout, Transport: transport}
}

func loadOTLPTLS(certificateKeys, clientCertificateKeys, clientKeyKeys []string, readEnv func(string) string) (*x509.CertPool, []tls.Certificate, bool) {
	rootCAs := readCertPoolFromEnv(readEnv, certificateKeys...)
	var certificates []tls.Certificate
	if certificate, ok := readCertificateFromEnv(readEnv, clientCertificateKeys, clientKeyKeys); ok {
		certificates = []tls.Certificate{certificate}
	}
	return rootCAs, certificates, rootCAs != nil || len(certificates) > 0
}

func readCertPoolFromEnv(readEnv func(string) string, keys ...string) *x509.CertPool {
	for _, key := range keys {
		certificatePath := readEnv(key)
		if certificatePath == "" {
			continue
		}
		rootCAs, err := readCertPool(certificatePath)
		if err == nil {
			return rootCAs
		}
	}
	return nil
}

func readCertificateFromEnv(readEnv func(string) string, certificateKeys, keyKeys []string) (tls.Certificate, bool) {
	for index, certificateKey := range certificateKeys {
		if index >= len(keyKeys) {
			break
		}
		certificatePath := readEnv(certificateKey)
		keyPath := readEnv(keyKeys[index])
		if certificatePath == "" || keyPath == "" {
			continue
		}
		certificate, err := readCertificate(certificatePath, keyPath)
		if err == nil {
			return certificate, true
		}
	}
	return tls.Certificate{}, false
}

func readCertPool(certificatePath string) (*x509.CertPool, error) {
	certificatePEM, err := readFile(certificatePath)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(certificatePEM) {
		return nil, errors.New("certificate not added")
	}
	return pool, nil
}

func readCertificate(certificatePath, keyPath string) (tls.Certificate, error) {
	certificatePEM, err := readFile(certificatePath)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyPEM, err := readFile(keyPath)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.X509KeyPair(certificatePEM, keyPEM)
}

func readFile(filePath string) ([]byte, error) {
	absolutePath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, err
	}
	resolvedPath, err := filepath.EvalSymlinks(absolutePath)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(string(os.PathSeparator))
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	relativePath, err := filepath.Rel(string(os.PathSeparator), resolvedPath)
	if err != nil {
		return nil, err
	}
	file, err := root.Open(relativePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return io.ReadAll(file)
}

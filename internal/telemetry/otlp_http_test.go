// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT

package telemetry

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewOTLPHTTPClientDoesNotInheritDefaultTransportTLSWeakening(t *testing.T) {
	originalTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	http.DefaultTransport = &http.Transport{
		TLSClientConfig: &tls.Config{ // #nosec G402
			InsecureSkipVerify: true,
			RootCAs:            x509.NewCertPool(),
			Certificates:       []tls.Certificate{{}},
			ServerName:         "inherited.example",
			VerifyConnection:   func(tls.ConnectionState) error { return nil },
		},
	}

	client := newOTLPHTTPClient(time.Second, nil, nil, nil, os.Getenv)
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("client.Transport type = %T, want *http.Transport", client.Transport)
	}
	if transport.TLSClientConfig != nil {
		t.Fatalf("TLSClientConfig = %+v, want no inherited TLS settings", transport.TLSClientConfig)
	}
	if transport.DialTLSContext != nil {
		t.Fatal("DialTLSContext inherited from http.DefaultTransport")
	}
}

func TestReadCertificateFromEnvFallsBackWhenSpecificPairIsInvalid(t *testing.T) {
	commonCertificate, commonKey := writeCertificatePair(t, "common")
	invalidCertificate := filepath.Join(t.TempDir(), "invalid-certificate.pem")
	if err := os.WriteFile(invalidCertificate, []byte("not PEM"), 0o600); err != nil {
		t.Fatalf("os.WriteFile invalid certificate: %v", err)
	}
	invalidKey := filepath.Join(t.TempDir(), "invalid-key.pem")
	if err := os.WriteFile(invalidKey, []byte("not PEM"), 0o600); err != nil {
		t.Fatalf("os.WriteFile invalid key: %v", err)
	}

	certificateKeys := []string{"TEST_SPECIFIC_CLIENT_CERTIFICATE", "TEST_CLIENT_CERTIFICATE"}
	keyKeys := []string{"TEST_SPECIFIC_CLIENT_KEY", "TEST_CLIENT_KEY"}
	t.Setenv("TEST_CLIENT_CERTIFICATE", commonCertificate)
	t.Setenv("TEST_CLIENT_KEY", commonKey)
	t.Setenv("TEST_SPECIFIC_CLIENT_CERTIFICATE", invalidCertificate)
	t.Setenv("TEST_SPECIFIC_CLIENT_KEY", invalidKey)

	if _, ok := readCertificateFromEnv(os.Getenv, certificateKeys, keyKeys); !ok {
		t.Fatal("readCertificateFromEnv discarded a valid common pair after invalid specific settings")
	}
}

func TestReadCertPoolFromEnvFallsBackWhenSpecificCertificateIsInvalid(t *testing.T) {
	commonCertificate, _ := writeCertificatePair(t, "common")
	invalidCertificate := filepath.Join(t.TempDir(), "invalid-certificate.pem")
	if err := os.WriteFile(invalidCertificate, []byte("not PEM"), 0o600); err != nil {
		t.Fatalf("os.WriteFile invalid certificate: %v", err)
	}

	t.Setenv("TEST_SPECIFIC_CERTIFICATE", invalidCertificate)
	t.Setenv("TEST_CERTIFICATE", commonCertificate)
	if readCertPoolFromEnv(os.Getenv, "TEST_SPECIFIC_CERTIFICATE", "TEST_CERTIFICATE") == nil {
		t.Fatal("readCertPoolFromEnv discarded a valid common CA after an invalid specific CA")
	}
}

func TestLoadOTLPTLSKeepsIndependentlyValidComponents(t *testing.T) {
	clientCertificate, clientKey := writeCertificatePair(t, "client")
	invalidCA := filepath.Join(t.TempDir(), "invalid-ca.pem")
	if err := os.WriteFile(invalidCA, []byte("not PEM"), 0o600); err != nil {
		t.Fatalf("os.WriteFile invalid CA: %v", err)
	}
	invalidKey := filepath.Join(t.TempDir(), "invalid-key.pem")
	if err := os.WriteFile(invalidKey, []byte("not PEM"), 0o600); err != nil {
		t.Fatalf("os.WriteFile invalid key: %v", err)
	}

	certificateKeys := []string{"TEST_CERTIFICATE"}
	clientCertificateKeys := []string{"TEST_CLIENT_CERTIFICATE"}
	clientKeyKeys := []string{"TEST_CLIENT_KEY"}

	t.Run("invalid CA with valid client certificate", func(t *testing.T) {
		t.Setenv("TEST_CERTIFICATE", invalidCA)
		t.Setenv("TEST_CLIENT_CERTIFICATE", clientCertificate)
		t.Setenv("TEST_CLIENT_KEY", clientKey)
		rootCAs, certificates, configured := loadOTLPTLS(certificateKeys, clientCertificateKeys, clientKeyKeys, os.Getenv)
		if rootCAs != nil {
			t.Error("rootCAs is not nil")
		}
		if len(certificates) != 1 {
			t.Fatalf("len(certificates) = %d, want 1", len(certificates))
		}
		if !configured {
			t.Error("tlsConfigured = false, want true")
		}
	})

	t.Run("valid CA with invalid client certificate", func(t *testing.T) {
		t.Setenv("TEST_CERTIFICATE", clientCertificate)
		t.Setenv("TEST_CLIENT_CERTIFICATE", clientCertificate)
		t.Setenv("TEST_CLIENT_KEY", invalidKey)
		rootCAs, certificates, configured := loadOTLPTLS(certificateKeys, clientCertificateKeys, clientKeyKeys, os.Getenv)
		if rootCAs == nil {
			t.Error("rootCAs is nil")
		}
		if len(certificates) != 0 {
			t.Errorf("len(certificates) = %d, want 0", len(certificates))
		}
		if !configured {
			t.Error("tlsConfigured = false, want true")
		}
	})
}

func TestNewOTLPMetricHTTPClientKeepsValidCAWithInvalidMetricClientCertificate(t *testing.T) {
	clientCertificate, _ := writeCertificatePair(t, "client")
	invalidKey := filepath.Join(t.TempDir(), "invalid-key.pem")
	if err := os.WriteFile(invalidKey, []byte("not PEM"), 0o600); err != nil {
		t.Fatalf("os.WriteFile invalid key: %v", err)
	}

	t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", clientCertificate)
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CERTIFICATE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_KEY", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CLIENT_CERTIFICATE", clientCertificate)
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CLIENT_KEY", invalidKey)

	client := newOTLPMetricHTTPClient(time.Second)
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("client.Transport type = %T, want *http.Transport", client.Transport)
	}
	if transport.TLSClientConfig == nil || transport.TLSClientConfig.RootCAs == nil {
		t.Fatal("valid CA was discarded with invalid metric client certificate")
	}
	if len(transport.TLSClientConfig.Certificates) != 0 {
		t.Fatalf("len(Certificates) = %d, want 0", len(transport.TLSClientConfig.Certificates))
	}
}

func TestNewOTLPMetricHTTPClientFallsBackToValidCommonTLS(t *testing.T) {
	commonCertificate, commonKey := writeCertificatePair(t, "common")
	invalidCertificate := filepath.Join(t.TempDir(), "invalid-certificate.pem")
	if err := os.WriteFile(invalidCertificate, []byte("not PEM"), 0o600); err != nil {
		t.Fatalf("os.WriteFile invalid certificate: %v", err)
	}
	invalidKey := filepath.Join(t.TempDir(), "invalid-key.pem")
	if err := os.WriteFile(invalidKey, []byte("not PEM"), 0o600); err != nil {
		t.Fatalf("os.WriteFile invalid key: %v", err)
	}

	t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", commonCertificate)
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CERTIFICATE", invalidCertificate)
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE", commonCertificate)
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_KEY", commonKey)
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CLIENT_CERTIFICATE", invalidCertificate)
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CLIENT_KEY", invalidKey)

	client := newOTLPMetricHTTPClient(time.Second)
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("client.Transport type = %T, want *http.Transport", client.Transport)
	}
	if transport.TLSClientConfig == nil || transport.TLSClientConfig.RootCAs == nil {
		t.Fatal("invalid metric CA discarded valid common CA")
	}
	if len(transport.TLSClientConfig.Certificates) != 1 {
		t.Fatalf("len(Certificates) = %d, want valid common client certificate", len(transport.TLSClientConfig.Certificates))
	}
}

func TestNewOTLPMetricHTTPClientTrimsSpacePaddedTLSPaths(t *testing.T) {
	clientCertificate, clientKey := writeCertificatePair(t, "client")
	t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_KEY", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CERTIFICATE", " "+clientCertificate+" ")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CLIENT_CERTIFICATE", "\t"+clientCertificate+"\n")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CLIENT_KEY", " "+clientKey+" ")

	client := newOTLPMetricHTTPClient(time.Second)
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("client.Transport type = %T, want *http.Transport", client.Transport)
	}
	if transport.TLSClientConfig == nil || transport.TLSClientConfig.RootCAs == nil {
		t.Fatal("space-padded CA path was not loaded")
	}
	if len(transport.TLSClientConfig.Certificates) != 1 {
		t.Fatalf("len(Certificates) = %d, want space-padded client paths loaded", len(transport.TLSClientConfig.Certificates))
	}
}

func TestReadFileFollowsAbsoluteSymlinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.pem")
	contents := []byte("certificate")
	if err := os.WriteFile(target, contents, 0o600); err != nil {
		t.Fatalf("os.WriteFile target: %v", err)
	}
	link := filepath.Join(dir, "link.pem")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("os.Symlink: %v", err)
	}

	got, err := readFile(link)
	if err != nil {
		t.Fatalf("readFile symlink: %v", err)
	}
	if !bytes.Equal(got, contents) {
		t.Fatalf("readFile symlink = %q, want %q", got, contents)
	}
}

func writeCertificatePair(t *testing.T, name string) (certificatePath, keyPath string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	template := x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	certificateDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("x509.CreateCertificate: %v", err)
	}

	dir := t.TempDir()
	certificatePath = filepath.Join(dir, name+"-certificate.pem")
	keyPath = filepath.Join(dir, name+"-key.pem")
	certificatePEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificateDER})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	if err := os.WriteFile(certificatePath, certificatePEM, 0o600); err != nil {
		t.Fatalf("os.WriteFile certificate: %v", err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatalf("os.WriteFile key: %v", err)
	}
	return certificatePath, keyPath
}

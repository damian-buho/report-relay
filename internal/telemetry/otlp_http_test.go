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

	client := newOTLPHTTPClient(time.Second, nil, nil, nil)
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

func TestFirstCompletePairDoesNotMixScopes(t *testing.T) {
	const (
		specificCertificateKey   = "TEST_SPECIFIC_CLIENT_CERTIFICATE"
		specificKeyKey           = "TEST_SPECIFIC_CLIENT_KEY"
		commonCertificateKey     = "TEST_CLIENT_CERTIFICATE"
		commonKeyKey             = "TEST_CLIENT_KEY"
		specificCertificateValue = "specific-certificate"
		specificKeyValue         = "specific-key"
		commonCertificateValue   = "common-certificate"
		commonKeyValue           = "common-key"
	)
	allKeys := []string{specificCertificateKey, specificKeyKey, commonCertificateKey, commonKeyKey}
	certificateKeys := []string{specificCertificateKey, commonCertificateKey}
	keyKeys := []string{specificKeyKey, commonKeyKey}
	commonPair := map[string]string{commonCertificateKey: commonCertificateValue, commonKeyKey: commonKeyValue}

	tests := []struct {
		name        string
		environment map[string]string
		wantCert    string
		wantKey     string
	}{
		{name: "complete common pair", environment: commonPair, wantCert: commonCertificateValue, wantKey: commonKeyValue},
		{name: "incomplete specific certificate", environment: mergeEnv(commonPair, map[string]string{specificCertificateKey: specificCertificateValue}), wantCert: commonCertificateValue, wantKey: commonKeyValue},
		{name: "incomplete specific key", environment: mergeEnv(commonPair, map[string]string{specificKeyKey: specificKeyValue}), wantCert: commonCertificateValue, wantKey: commonKeyValue},
		{name: "complete specific pair", environment: mergeEnv(commonPair, map[string]string{specificCertificateKey: specificCertificateValue, specificKeyKey: specificKeyValue}), wantCert: specificCertificateValue, wantKey: specificKeyValue},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, key := range allKeys {
				t.Setenv(key, "")
			}
			for key, value := range test.environment {
				t.Setenv(key, value)
			}

			certificatePath, keyPath, ok := firstCompletePair(certificateKeys, keyKeys)
			if !ok {
				t.Fatal("firstCompletePair found no complete pair")
			}
			if certificatePath != test.wantCert {
				t.Errorf("certificatePath = %q, want %q", certificatePath, test.wantCert)
			}
			if keyPath != test.wantKey {
				t.Errorf("keyPath = %q, want %q", keyPath, test.wantKey)
			}
		})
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
		rootCAs, certificates, configured := loadOTLPTLS(certificateKeys, clientCertificateKeys, clientKeyKeys)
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
		rootCAs, certificates, configured := loadOTLPTLS(certificateKeys, clientCertificateKeys, clientKeyKeys)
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

func mergeEnv(base, extra map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(extra))
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range extra {
		merged[key] = value
	}
	return merged
}

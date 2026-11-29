package main

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFrontendForwardsMCPWithRotatingClientCertificate(test *testing.T) {
	first := clientCredential(test, 1)
	second := clientCredential(test, 2)
	clients := x509.NewCertPool()
	if !clients.AppendCertsFromPEM(first) || !clients.AppendCertsFromPEM(second) {
		test.Fatal("invalid client certificates")
	}
	finishStream := make(chan struct{})
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/mcp" || request.URL.Query().Get("trace") != "1" ||
			!slices.Equal(request.Header.Values(actorHeader), []string{"mcp/testmcp-1"}) {
			test.Errorf("unexpected upstream path or Actor header: %s %v", request.URL, request.Header.Values(actorHeader))
		}
		if request.Header.Get("Authorization") != "" || request.Header.Get("MCP-Session-Id") != "test-session" ||
			request.Header.Get("MCP-Protocol-Version") != "2025-11-25" || request.Header.Get("Accept") != "application/json, text/event-stream" {
			test.Error("proxy leaked authorization or changed MCP headers")
		}
		writer.Header().Set("MCP-Session-Id", "test-session")
		writer.Header().Set("X-Client-Serial", request.TLS.PeerCertificates[0].SerialNumber.String())
		switch request.Method {
		case http.MethodPost:
			if body, err := io.ReadAll(request.Body); err != nil || string(body) != `{"method":"tools/list"}` {
				test.Errorf("unexpected upstream body: %q (%v)", body, err)
			}
			writer.WriteHeader(http.StatusAccepted)
		case http.MethodDelete:
			writer.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			writer.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(writer, "data: first\n\n")
			writer.(http.Flusher).Flush()
			select {
			case <-request.Context().Done():
			case <-finishStream:
			}
		default:
			test.Errorf("unexpected upstream method: %s", request.Method)
		}
	}))
	upstream.TLS = &tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: clients}
	upstream.StartTLS()
	defer upstream.Close()
	defer close(finishStream)

	directory := test.TempDir()
	caPath := filepath.Join(directory, "ca.pem")
	credentialPath := filepath.Join(directory, "credential.pem")
	writeFile(test, caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: upstream.Certificate().Raw}))
	writeFile(test, credentialPath, first)
	frontend, err := newFrontend(upstream.URL, "mcp/testmcp-1", caPath, credentialPath)
	if err != nil {
		test.Fatal(err)
	}
	server := httptest.NewServer(frontend)
	defer server.Close()
	client := server.Client()
	client.Timeout = 5 * time.Second

	callMCP := func(method, body, serial string, status int) *http.Response {
		test.Helper()
		request, err := http.NewRequest(method, server.URL+"/mcp?trace=1", strings.NewReader(body))
		if err != nil {
			test.Fatal(err)
		}
		request.Header[actorHeader] = []string{"untrusted/first", "untrusted/second"}
		request.Header.Set("Authorization", "Bearer discarded")
		request.Header.Set("MCP-Session-Id", "test-session")
		request.Header.Set("MCP-Protocol-Version", "2025-11-25")
		request.Header.Set("Accept", "application/json, text/event-stream")
		response, err := client.Do(request)
		if err != nil {
			test.Fatal(err)
		}
		if response.StatusCode != status || response.Header.Get("MCP-Session-Id") != "test-session" ||
			response.Header.Get("X-Client-Serial") != serial {
			response.Body.Close()
			test.Fatalf("unexpected response: %v %v", response.Status, response.Header)
		}
		return response
	}

	callMCP(http.MethodPost, `{"method":"tools/list"}`, "1", http.StatusAccepted).Body.Close()
	writeFile(test, credentialPath, second)
	upstream.CloseClientConnections()
	callMCP(http.MethodDelete, "", "2", http.StatusNoContent).Body.Close()
	stream := callMCP(http.MethodGet, "", "2", http.StatusOK)
	defer stream.Body.Close()
	if line, err := bufio.NewReader(stream.Body).ReadString('\n'); err != nil || line != "data: first\n" {
		test.Fatalf("first SSE event was not available before the upstream finished: %q (%v)", line, err)
	}
}

func TestFrontendServesHealthLocallyAndRestrictsRoutes(test *testing.T) {
	directory := test.TempDir()
	credentialPath := filepath.Join(directory, "credential.pem")
	writeFile(test, credentialPath, clientCredential(test, 1))
	frontend, err := newFrontend("https://127.0.0.1:1", "mcp/testmcp-1", credentialPath, credentialPath)
	if err != nil {
		test.Fatal(err)
	}
	for _, scenario := range []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/healthz", http.StatusOK},
		{http.MethodGet, "/other", http.StatusNotFound},
		{http.MethodPut, "/mcp", http.StatusMethodNotAllowed},
	} {
		recorder := httptest.NewRecorder()
		frontend.ServeHTTP(recorder, httptest.NewRequest(scenario.method, scenario.path, nil))
		if recorder.Code != scenario.status {
			test.Errorf("%s %s returned %d, want %d", scenario.method, scenario.path, recorder.Code, scenario.status)
		}
	}
}

func clientCredential(test *testing.T, serial int64) []byte {
	test.Helper()
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		test.Fatal(err)
	}
	now := time.Now()
	certificate := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: "test frontend"},
		NotBefore:    now.Add(-time.Minute),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	certBytes, err := x509.CreateCertificate(rand.Reader, certificate, certificate, publicKey, privateKey)
	if err != nil {
		test.Fatal(err)
	}
	keyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		test.Fatal(err)
	}
	return append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certBytes}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyBytes})...)
}

func writeFile(test *testing.T, path string, content []byte) {
	test.Helper()
	if err := os.WriteFile(path, content, 0600); err != nil {
		test.Fatal(err)
	}
}

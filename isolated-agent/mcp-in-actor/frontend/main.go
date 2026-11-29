package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

const actorHeader = "Ate-Target-Actor"

func main() {
	frontend, err := newFrontend(os.Getenv("ROUTER_URL"), os.Getenv("TARGET_ACTOR"),
		"/run/substrate-servicedns/trust-bundle.pem", "/run/substrate-podidentity/credential-bundle.pem")
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           frontend,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

func newFrontend(routerURL, actor, caPath, credentialPath string) (http.Handler, error) {
	router, err := url.Parse(routerURL)
	if err != nil || router.Scheme != "https" || router.Hostname() == "" || router.User != nil ||
		(router.Path != "" && router.Path != "/") || router.RawPath != "" || router.RawQuery != "" ||
		router.ForceQuery || router.Fragment != "" {
		return nil, fmt.Errorf("ROUTER_URL must be an HTTPS origin")
	}
	atespace, name, found := strings.Cut(actor, "/")
	if !found || atespace == "" || name == "" || strings.ContainsAny(name, "/") || strings.ContainsAny(actor, " \t\r\n") {
		return nil, fmt.Errorf("TARGET_ACTOR must be <atespace>/<actor>")
	}
	caBundle, err := os.ReadFile(caPath)
	if err != nil {
		return nil, fmt.Errorf("read router CA: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caBundle) {
		return nil, fmt.Errorf("router CA bundle contains no certificates")
	}
	loadClientCert := func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
		cert, err := tls.LoadX509KeyPair(credentialPath, credentialPath)
		if err != nil {
			return nil, fmt.Errorf("load router client credential: %w", err)
		}
		return &cert, nil
	}
	if _, err := loadClientCert(nil); err != nil {
		return nil, err
	}

	proxy := &httputil.ReverseProxy{
		Transport: &http.Transport{
			DialContext:         (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			TLSHandshakeTimeout: 5 * time.Second,
			IdleConnTimeout:     60 * time.Second,
			ForceAttemptHTTP2:   true,
			DisableCompression:  true,
			TLSClientConfig: &tls.Config{
				MinVersion:           tls.VersionTLS12,
				RootCAs:              roots,
				GetClientCertificate: loadClientCert,
			},
		},
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(router)
			request.Out.Header.Set(actorHeader, actor)
			request.Out.Header.Del("Authorization")
			request.Out.Header.Del("Connection")
			request.Out.Header.Del("Upgrade")
		},
		FlushInterval: -1,
	}
	frontend := http.NewServeMux()
	frontend.HandleFunc("/healthz", func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	frontend.HandleFunc("/mcp", func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodGet, http.MethodPost, http.MethodDelete:
			proxy.ServeHTTP(writer, request)
		default:
			writer.Header().Set("Allow", "GET, POST, DELETE")
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	return frontend, nil
}

package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type InterfaceEndpointDescriptor struct {
	InterfaceName string
	Name          string
	Path          string
	Method        EndpointMethod
	Visibility    EndpointVisibility
	Description   string
	RequestSchema json.RawMessage
}

type DiscoveryCatalog struct {
	Endpoints []InterfaceEndpointDescriptor
}

type DiscoveryLoaderOptions struct {
	HTTPHost       string
	HTTPPort       int
	UnixSocketPath string
	Timeout        time.Duration
}

type rawEndpointEntry struct {
	Name         string          `json:"name"`
	Params       json.RawMessage `json:"params"`
	Description  string          `json:"description"`
	Public       string          `json:"public"`
	EndpointType string          `json:"endpoint_type"`
}

func LoadDiscoveryCatalogHTTP(ctx context.Context, options DiscoveryLoaderOptions) (DiscoveryCatalog, error) {
	host := options.HTTPHost
	if host == "" {
		host = DefaultHTTPHost
	}
	port := options.HTTPPort
	if port == 0 {
		port = DefaultHTTPPort
	}
	client := &http.Client{Timeout: resolvedTimeout(options.Timeout)}
	url := fmt.Sprintf("http://%s:%d%s", host, port, "/getEndpoints")
	return loadDiscoveryCatalog(ctx, client, url)
}

func LoadDiscoveryCatalogUnixSocket(ctx context.Context, socketPath string, timeout time.Duration) (DiscoveryCatalog, error) {
	if socketPath == "" {
		return DiscoveryCatalog{}, fmt.Errorf("socketPath is required")
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var dialer net.Dialer
			return dialer.DialContext(ctx, "unix", socketPath)
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: resolvedTimeout(timeout)}
	return loadDiscoveryCatalog(ctx, client, "http://localhost/getEndpoints")
}

func loadDiscoveryCatalog(ctx context.Context, client *http.Client, url string) (DiscoveryCatalog, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return DiscoveryCatalog{}, err
	}
	res, err := client.Do(req)
	if err != nil {
		return DiscoveryCatalog{}, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return DiscoveryCatalog{}, fmt.Errorf("getEndpoints returned %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	var payload map[string][]rawEndpointEntry
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return DiscoveryCatalog{}, err
	}
	catalog := DiscoveryCatalog{Endpoints: make([]InterfaceEndpointDescriptor, 0)}
	for interfaceName, entries := range payload {
		for _, entry := range entries {
			path, err := BuildInterfacePath(interfaceName, entry.Name)
			if err != nil {
				return DiscoveryCatalog{}, err
			}
			catalog.Endpoints = append(catalog.Endpoints, InterfaceEndpointDescriptor{
				InterfaceName: interfaceName,
				Name:          entry.Name,
				Path:          path,
				Method:        parseEndpointMethod(entry.EndpointType),
				Visibility:    parseEndpointVisibility(entry.Public),
				Description:   entry.Description,
				RequestSchema: entry.Params,
			})
		}
	}
	return catalog, nil
}

func resolvedTimeout(timeout time.Duration) time.Duration {
	if timeout <= 0 {
		return 10 * time.Second
	}
	return timeout
}

func parseEndpointMethod(value string) EndpointMethod {
	if strings.EqualFold(value, string(EndpointMethodPost)) {
		return EndpointMethodPost
	}
	return EndpointMethodGet
}

func parseEndpointVisibility(value string) EndpointVisibility {
	if strings.EqualFold(value, "true") {
		return EndpointVisibilityPublic
	}
	return EndpointVisibilityPrivate
}

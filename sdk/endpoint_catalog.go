package sdk

import "fmt"

type EndpointMethod string

const (
	EndpointMethodGet  EndpointMethod = "GET"
	EndpointMethodPost EndpointMethod = "POST"
)

type EndpointVisibility string

const (
	EndpointVisibilityPublic  EndpointVisibility = "public"
	EndpointVisibilityPrivate EndpointVisibility = "private"
)

type TransportKind string

const (
	TransportKindHTTP           TransportKind = "http"
	TransportKindUnixSocketHTTP TransportKind = "unix_socket_http"
)

type EndpointDescriptor struct {
	Name        string
	Path        string
	Method      EndpointMethod
	Visibility  EndpointVisibility
	Description string
}

const (
	DynamicInterfacePathPattern = "/{interfaceName}-{endpointName}"
	DefaultHTTPHost             = "127.0.0.1"
	DefaultHTTPPort             = 55280
	DefaultIPCSocketPath        = "cube.sock"
)

var DiscoveryEndpoints = []EndpointDescriptor{
	{
		Name:        "getEndpoints",
		Path:        "/getEndpoints",
		Method:      EndpointMethodGet,
		Visibility:  EndpointVisibilityPublic,
		Description: "Returns the registered API surface grouped by interface.",
	},
	{
		Name:        "getCubeSocketPath",
		Path:        "/getCubeSocketPath",
		Method:      EndpointMethodGet,
		Visibility:  EndpointVisibilityPublic,
		Description: "Returns the resolved Unix socket path for the local IPC transport.",
	},
	{
		Name:        "openapi",
		Path:        "/openapi.json",
		Method:      EndpointMethodGet,
		Visibility:  EndpointVisibilityPublic,
		Description: "Returns an OpenAPI-like document built from registered endpoint metadata.",
	},
}

func BuildInterfacePath(interfaceName string, endpointName string) (string, error) {
	if interfaceName == "" {
		return "", fmt.Errorf("interfaceName is required")
	}
	if endpointName == "" {
		return "", fmt.Errorf("endpointName is required")
	}
	return "/" + interfaceName + "-" + endpointName, nil
}
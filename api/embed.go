// Package api holds fetcharr's OpenAPI spec. The client and models in pkg/client and the server in
// internal/events/webhook_server are generated from it, run `go generate ./api/` after changing it.
package api

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed openapi.yaml
var Spec []byte

type spec struct {
	// Security is the default for operations without their own
	Security []any `yaml:"security"`
	Servers  []struct {
		Url string `yaml:"url"`
	} `yaml:"servers"`
	Paths map[string]map[string]struct {
		Security *[]any `yaml:"security"`
	} `yaml:"paths"`
}

// BasePath returns the path all operations are served under.
func BasePath() (string, error) {
	s, err := parse()
	if err != nil {
		return "", err
	}
	return s.Servers[0].Url, nil
}

// Operation identifies an operation by its method and its path relative to BasePath.
type Operation struct {
	Method string
	Path   string
}

// ProtectedOperations returns the operations with a security requirement, either their own or the spec's default.
func ProtectedOperations() ([]Operation, error) {
	s, err := parse()
	if err != nil {
		return nil, err
	}

	var ops []Operation
	for path, operations := range s.Paths {
		for method, op := range operations {
			security := s.Security
			if op.Security != nil {
				security = *op.Security
			}
			if len(security) > 0 {
				ops = append(ops, Operation{Method: strings.ToUpper(method), Path: path})
			}
		}
	}
	return ops, nil
}

func parse() (*spec, error) {
	var s spec
	if err := yaml.Unmarshal(Spec, &s); err != nil {
		return nil, fmt.Errorf("could not parse openapi spec: %w", err)
	}
	if len(s.Servers) != 1 {
		return nil, errors.New("openapi spec must define exactly one server")
	}
	return &s, nil
}

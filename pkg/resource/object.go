package resource

import (
	"fmt"
	"strings"
)

type Object struct {
	APIVersion string                 `json:"apiVersion,omitempty"`
	Kind       string                 `json:"kind,omitempty"`
	Metadata   ObjectMetadata         `json:"metadata,omitempty"`
	Spec       map[string]interface{} `json:"spec,omitempty"`
	Status     map[string]interface{} `json:"status,omitempty"`
}

type ObjectMetadata struct {
	Name        string            `json:"name,omitempty"`
	Namespace   string            `json:"namespace,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

func (o *Object) GroupVersionKind() (string, string, string) {
	gvk := parseGVK(o.APIVersion)
	return gvk.group, gvk.version, o.Kind
}

type gvkParts struct {
	group, version string
}

func parseGVK(apiVersion string) gvkParts {
	if apiVersion == "" {
		return gvkParts{"", "v1"}
	}
	for i := 0; i < len(apiVersion); i++ {
		if apiVersion[i] == '/' {
			return gvkParts{apiVersion[:i], apiVersion[i+1:]}
		}
	}
	return gvkParts{"", apiVersion}
}

func NestedString(obj map[string]interface{}, fields ...string) (string, bool) {
	val, found := nestedValue(obj, fields...)
	if !found {
		return "", false
	}
	s, ok := val.(string)
	return s, ok
}

func NestedInt64(obj map[string]interface{}, fields ...string) (int64, bool) {
	val, found := nestedValue(obj, fields...)
	if !found {
		return 0, false
	}
	switch v := val.(type) {
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	}
	return 0, false
}

func nestedValue(obj map[string]interface{}, fields ...string) (interface{}, bool) {
	current := obj
	for i, field := range fields {
		if i == len(fields)-1 {
			val, ok := current[field]
			return val, ok
		}
		next, ok := current[field]
		if !ok {
			return nil, false
		}
		nextMap, ok := next.(map[string]interface{})
		if !ok {
			return nil, false
		}
		current = nextMap
	}
	return nil, false
}

func SetNestedField(obj map[string]interface{}, value interface{}, fields ...string) error {
	if len(fields) == 0 {
		return fmt.Errorf("no fields provided")
	}
	current := obj
	for _, field := range fields[:len(fields)-1] {
		next, ok := current[field]
		if !ok {
			next = make(map[string]interface{})
			current[field] = next
		}
		nextMap, ok := next.(map[string]interface{})
		if !ok {
			return fmt.Errorf("field %q is not a map", field)
		}
		current = nextMap
	}
	current[fields[len(fields)-1]] = value
	return nil
}

func ResourceName(kind string) string {
	return strings.ToLower(kind) + "s"
}

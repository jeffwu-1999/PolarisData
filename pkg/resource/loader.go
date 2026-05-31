package resource

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

type Values struct {
	Namespace string
	Version   string
	Replicas  int32
	Extra     map[string]interface{}
}

func LoadFile(filePath string, values *Values) ([]*unstructured.Unstructured, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", filePath, err)
	}

	if values != nil {
		tmpl, err := template.New(filepath.Base(filePath)).Parse(string(data))
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", filePath, err)
		}
		var buf strings.Builder
		if err := tmpl.Execute(&buf, map[string]interface{}{
			"Values": values,
		}); err != nil {
			return nil, fmt.Errorf("render template %s: %w", filePath, err)
		}
		data = []byte(buf.String())
	}

	var resources []*unstructured.Unstructured
	for _, doc := range splitYAMLDocs(string(data)) {
		if strings.TrimSpace(doc) == "" {
			continue
		}
		obj := &unstructured.Unstructured{}
		if err := yaml.Unmarshal([]byte(doc), obj); err != nil {
			return nil, fmt.Errorf("parse yaml doc %s: %w", filePath, err)
		}
		if obj.GetKind() == "" {
			continue
		}
		resources = append(resources, obj)
	}

	return resources, nil
}

func splitYAMLDocs(data string) []string {
	var docs []string
	for _, doc := range strings.Split(data, "\n---\n") {
		trimmed := strings.TrimSpace(doc)
		if trimmed != "" {
			docs = append(docs, trimmed)
		}
	}
	return docs
}

func LoadDir(dirPath string, values *Values) ([]*unstructured.Unstructured, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("read dir %s: %w", dirPath, err)
	}

	var resources []*unstructured.Unstructured
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := filepath.Ext(entry.Name())
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		fileRes, err := LoadFile(filepath.Join(dirPath, entry.Name()), values)
		if err != nil {
			return nil, err
		}
		resources = append(resources, fileRes...)
	}

	return resources, nil
}

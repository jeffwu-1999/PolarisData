package resource

import (
	"fmt"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"polarisdata/pkg/plugin"
)

func TopologicalSort(defs []plugin.ResourceDef, resources map[string][]*unstructured.Unstructured) ([][]*unstructured.Unstructured, error) {
	graph := make(map[string]map[string]struct{})
	for _, def := range defs {
		if _, ok := graph[def.Name]; !ok {
			graph[def.Name] = make(map[string]struct{})
		}
		for _, dep := range def.DependsOn {
			graph[def.Name][dep] = struct{}{}
		}
	}

	visited := make(map[string]int)
	var order []string

	var dfs func(name string) error
	dfs = func(name string) error {
		if visited[name] == 1 {
			return fmt.Errorf("circular dependency detected involving %q", name)
		}
		if visited[name] == 2 {
			return nil
		}
		visited[name] = 1
		for dep := range graph[name] {
			if _, ok := graph[dep]; !ok {
				return fmt.Errorf("dependency %q for %q not found in resource defs", dep, name)
			}
			if err := dfs(dep); err != nil {
				return err
			}
		}
		visited[name] = 2
		order = append(order, name)
		return nil
	}

	for _, def := range defs {
		if visited[def.Name] == 0 {
			if err := dfs(def.Name); err != nil {
				return nil, err
			}
		}
	}

	var result [][]*unstructured.Unstructured
	for _, name := range order {
		if res, ok := resources[name]; ok {
			result = append(result, res)
		}
	}

	return result, nil
}

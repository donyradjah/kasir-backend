package route_helper

import (
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type Endpoint struct {
	Method string
	Path   string
}

type GroupedEndpoint struct {
	Path    string
	Methods []string
}

// GroupEndpointsByPath mengelompokkan endpoint berdasarkan path-nya
func GroupEndpointsByPath(endpoints []Endpoint) map[string][]string {
	grouped := make(map[string][]string)

	for _, ep := range endpoints {
		// Jika path sudah ada, tambahkan method-nya
		grouped[ep.Path] = append(grouped[ep.Path], ep.Method)
	}

	// Urutkan methods untuk setiap path
	for path := range grouped {
		sort.Strings(grouped[path])
	}

	return grouped
}

// GroupedEndpointsList mengembalikan hasil grouping dalam bentuk slice
func GroupedEndpointsList(endpoints []Endpoint) []GroupedEndpoint {
	grouped := GroupEndpointsByPath(endpoints)
	result := make([]GroupedEndpoint, 0, len(grouped))

	for path, methods := range grouped {
		result = append(result, GroupedEndpoint{
			Path:    path,
			Methods: methods,
		})
	}

	// Urutkan berdasarkan path
	sort.Slice(result, func(i, j int) bool {
		return result[i].Path < result[j].Path
	})

	return result
}

// ParseEndpoints mengubah string input menjadi slice Endpoint
func ParseEndpoints(lines []string) []Endpoint {
	var endpoints []Endpoint

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 2 {
			endpoints = append(endpoints, Endpoint{
				Method: parts[0],
				Path:   parts[1],
			})
		}
	}

	return endpoints
}

// PrintGrouped mencetak hasil grouping dengan format yang rapi
func PrintGrouped(grouped []GroupedEndpoint) {
	for _, g := range grouped {
		log.Printf("%-40s [%s]\n", g.Path, strings.Join(g.Methods, ", "))
	}
}

func PrintRoutes(app *fiber.App) {
	var data []string
	for _, route := range app.Stack() {
		for _, r := range route {
			if r.Method == fiber.MethodPost || r.Method == fiber.MethodPut || r.Method == fiber.MethodDelete {
				data = append(data, fmt.Sprintf("%s %s", r.Method, r.Path))
			}
		}
	}

	// Parse endpoint dari string
	endpoints := ParseEndpoints(data)

	// Grouping endpoint
	grouped := GroupedEndpointsList(endpoints)

	// Print hasil grouping
	PrintGrouped(grouped)
}

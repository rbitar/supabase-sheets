package sheets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

type supabaseConfig struct {
	projectRef string
	serviceKey string
	baseURL    string
}

type supabaseTableInfo struct {
	name       string
	columns    []string
	primaryKey string
}

type supabaseState struct {
	config      supabaseConfig
	tables      []supabaseTableInfo
	tableName   string
	columns     []string
	primaryKey  string
	rowPKs      []string // primary key value per data row
	deletedPKs  []string // PKs of rows deleted locally, pending sync
}

func newSupabaseConfig(projectRef, serviceKey string) supabaseConfig {
	return supabaseConfig{
		projectRef: projectRef,
		serviceKey: serviceKey,
		baseURL:    fmt.Sprintf("https://%s.supabase.co", projectRef),
	}
}

func (c supabaseConfig) request(method, path string, body io.Reader) (*http.Request, error) {
	u := c.baseURL + path
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.serviceKey)
	req.Header.Set("Authorization", "Bearer "+c.serviceKey)
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

// fetchTables retrieves table names and their primary keys from the PostgREST OpenAPI spec.
func fetchTables(config supabaseConfig) ([]supabaseTableInfo, error) {
	req, err := config.request("GET", "/rest/v1/", nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Supabase: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("supabase returned %d: %s", resp.StatusCode, string(body))
	}

	var spec openAPISpec
	if err := json.NewDecoder(resp.Body).Decode(&spec); err != nil {
		return nil, fmt.Errorf("failed to parse OpenAPI spec: %w", err)
	}

	return parseTablesFromSpec(spec), nil
}

type openAPISpec struct {
	Paths       map[string]interface{} `json:"paths"`
	Definitions map[string]struct {
		Properties map[string]interface{} `json:"properties"`
		Required   []string               `json:"required"`
	} `json:"definitions"`
}

func parseTablesFromSpec(spec openAPISpec) []supabaseTableInfo {
	var tables []supabaseTableInfo

	for path := range spec.Paths {
		name := strings.TrimPrefix(path, "/")
		if name == "" || strings.Contains(name, "/") || strings.HasPrefix(name, "rpc/") {
			continue
		}

		info := supabaseTableInfo{name: name}

		if def, ok := spec.Definitions[name]; ok {
			for colName := range def.Properties {
				info.columns = append(info.columns, colName)
			}
			sort.Strings(info.columns)

			// Heuristic: use "id" if present, otherwise first required field
			for _, col := range info.columns {
				if col == "id" {
					info.primaryKey = "id"
					break
				}
			}
			if info.primaryKey == "" && len(def.Required) > 0 {
				info.primaryKey = def.Required[0]
			}
		}

		tables = append(tables, info)
	}

	sort.Slice(tables, func(i, j int) bool {
		return tables[i].name < tables[j].name
	})

	return tables
}

// fetchTableData retrieves all rows from a table.
func fetchTableData(config supabaseConfig, tableName string, columns []string) ([]map[string]interface{}, error) {
	selectParam := "*"
	if len(columns) > 0 {
		selectParam = strings.Join(columns, ",")
	}

	path := fmt.Sprintf("/rest/v1/%s?select=%s&limit=10000", url.PathEscape(tableName), url.QueryEscape(selectParam))
	req, err := config.request("GET", path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch table data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("supabase returned %d: %s", resp.StatusCode, string(body))
	}

	var rows []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, fmt.Errorf("failed to parse table data: %w", err)
	}

	return rows, nil
}

// patchRow updates a single row identified by its primary key.
func patchRow(config supabaseConfig, tableName, pkColumn, pkValue string, updates map[string]string) error {
	body, err := json.Marshal(updates)
	if err != nil {
		return err
	}

	path := fmt.Sprintf("/rest/v1/%s?%s=eq.%s",
		url.PathEscape(tableName),
		url.QueryEscape(pkColumn),
		url.QueryEscape(pkValue),
	)

	req, err := config.request("PATCH", path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Prefer", "return=minimal")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to update row: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("update failed (%d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// insertRow inserts a new row into the table.
func insertRow(config supabaseConfig, tableName string, data map[string]string) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	path := fmt.Sprintf("/rest/v1/%s", url.PathEscape(tableName))
	req, err := config.request("POST", path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Prefer", "return=minimal")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to insert row: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("insert failed (%d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// deleteRow deletes a row identified by its primary key.
func deleteRow(config supabaseConfig, tableName, pkColumn, pkValue string) error {
	path := fmt.Sprintf("/rest/v1/%s?%s=eq.%s",
		url.PathEscape(tableName),
		url.QueryEscape(pkColumn),
		url.QueryEscape(pkValue),
	)

	req, err := config.request("DELETE", path, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete row: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

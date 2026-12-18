// Package cdnsun provides a client for the CDNsun CDN API.
package cdnsun

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const endpoint = "https://cdnsun.com/api/"

// CdnApiClient can be reused across requests.
type CdnApiClient struct {
	username string
	password string
}

// NewCdnApiClient takes CDN API credentials, not the dashboard login.
func NewCdnApiClient(username, password string) (*CdnApiClient, error) {
	if username == "" || strings.Contains(username, ":") || password == "" {
		return nil, errors.New("invalid CDNsun API credentials")
	}
	return &CdnApiClient{username: username, password: password}, nil
}

// APIError contains the HTTP status and the decoded response body, if available.
type APIError struct {
	Message string
	Status  int
	Body    any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("CDNsun API error (HTTP %d)", e.Status)
}

// Get sends query parameters. Slices and arrays become repeated key[] pairs.
func (c *CdnApiClient) Get(path string, params map[string]any) (any, error) {
	query := url.Values{}
	for key, value := range params {
		v := reflect.ValueOf(value)
		if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
			for i := 0; i < v.Len(); i++ {
				if err := addParam(query, key+"[]", v.Index(i).Interface()); err != nil {
					return nil, err
				}
			}
		} else if err := addParam(query, key, value); err != nil {
			return nil, err
		}
	}
	return c.request(http.MethodGet, path, query.Encode(), nil)
}

func addParam(query url.Values, key string, value any) error {
	switch value.(type) {
	case string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
		query.Add(key, fmt.Sprint(value))
		return nil
	default:
		return errors.New("invalid CDNsun query parameter")
	}
}

// Post sends a JSON body, or no body if data is nil.
func (c *CdnApiClient) Post(path string, data any) (any, error) {
	return c.request(http.MethodPost, path, "", data)
}

// Put sends a JSON body, or no body if data is nil.
func (c *CdnApiClient) Put(path string, data any) (any, error) {
	return c.request(http.MethodPut, path, "", data)
}

// Delete sends a JSON body, or no body if data is nil.
func (c *CdnApiClient) Delete(path string, data any) (any, error) {
	return c.request(http.MethodDelete, path, "", data)
}

func (c *CdnApiClient) request(method, path, query string, data any) (any, error) {
	if strings.ContainsAny(path, ":\\#?%") || strings.IndexFunc(path, unicode.IsSpace) >= 0 || strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return nil, errors.New("invalid CDNsun API resource")
	}
	for part := range strings.SplitSeq(path, "/") {
		if part == "" || part == "." || part == ".." {
			return nil, errors.New("invalid CDNsun API resource")
		}
	}

	var body io.Reader
	if data != nil {
		payload, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(payload)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, endpoint+path, body)
	if err != nil {
		return nil, err
	}
	req.URL.RawQuery = query
	req.SetBasicAuth(c.username, c.password)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	value, err := decode(resp.Body)
	obj, _ := value.(map[string]any)
	code, _ := obj["response_code"].(json.Number)
	n, _ := code.Float64()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || obj["status"] == "error" || n >= 400 {
		message, ok := obj["message"].(string)
		if !ok {
			message = "CDNsun API error"
		}
		return nil, &APIError{Message: message, Status: resp.StatusCode, Body: value}
	}
	return value, err
}

func decode(body io.Reader) (any, error) {
	raw, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return nil, errors.New("invalid JSON in CDNsun response")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

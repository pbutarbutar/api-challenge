package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/pbutarbutar/api-challenge/internal/config"
	"github.com/pbutarbutar/api-challenge/internal/types"
)

type Client struct {
	cfg   config.Config
	httpc *http.Client
}

func New(cfg config.Config) *Client {
	return &Client{
		cfg:   cfg,
		httpc: &http.Client{Timeout: cfg.HTTPClientTimeout},
	}
}

func (c *Client) GetStudentByID(ctx context.Context, id string) (types.Student, error) {
	url := fmt.Sprintf("%s/api/v1/students/%s", c.cfg.BackendBaseURL, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return types.Student{}, err
	}
	if c.cfg.AuthBearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.AuthBearerToken)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpc.Do(req)
	if err != nil {
		return types.Student{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return types.Student{}, fmt.Errorf("student %s not found", id)
	}
	if resp.StatusCode >= 400 {
		return types.Student{}, fmt.Errorf("backend error: %s", resp.Status)
	}

	var s types.Student
	dec := json.NewDecoder(resp.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return types.Student{}, err
	}
	return s, nil
}

func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.BackendBaseURL+"/api/v1/health", nil)
	resp, err := c.httpc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return errors.New("backend unhealthy")
	}
	return nil
}

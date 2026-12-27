package api

import (
	"context"
	"fmt"
	"net/http"
)

// A paginação evita omitir sites e recursos em organizações maiores.
func (c *Client) Sites(ctx context.Context) ([]Site, error) {
	result := []Site{}
	for page := 1; page <= 100; page++ {
		var data struct {
			Sites      []Site `json:"sites"`
			Pagination struct {
				Total JSONCount `json:"total"`
			} `json:"pagination"`
		}
		if err := c.Call(ctx, http.MethodGet, c.OrgPath(fmt.Sprintf("/sites?pageSize=100&page=%d", page)), nil, &data); err != nil {
			return nil, err
		}
		result = append(result, data.Sites...)
		if len(result) >= int(data.Pagination.Total) || len(data.Sites) == 0 {
			return result, nil
		}
	}
	return nil, fmt.Errorf("a organização excede o limite de 10000 sites")
}

func (c *Client) Resources(ctx context.Context) ([]Resource, error) {
	result := []Resource{}
	for page := 1; page <= 100; page++ {
		var data struct {
			Resources  []Resource `json:"resources"`
			Pagination struct {
				Total JSONCount `json:"total"`
			} `json:"pagination"`
		}
		if err := c.Call(ctx, http.MethodGet, c.OrgPath(fmt.Sprintf("/public-resources?pageSize=100&page=%d", page)), nil, &data); err != nil {
			return nil, err
		}
		result = append(result, data.Resources...)
		if len(result) >= int(data.Pagination.Total) || len(data.Resources) == 0 {
			return result, nil
		}
	}
	return nil, fmt.Errorf("a organização excede o limite de 10000 recursos")
}

func (c *Client) Domains(ctx context.Context) ([]Domain, error) {
	result := []Domain{}
	for offset := 0; offset < 10000; offset += 100 {
		var data struct {
			Domains    []Domain `json:"domains"`
			Pagination struct {
				Total JSONCount `json:"total"`
			} `json:"pagination"`
		}
		if err := c.Call(ctx, http.MethodGet, c.OrgPath(fmt.Sprintf("/domains?limit=100&offset=%d", offset)), nil, &data); err != nil {
			return nil, err
		}
		result = append(result, data.Domains...)
		if len(result) >= int(data.Pagination.Total) || len(data.Domains) == 0 {
			return result, nil
		}
	}
	return nil, fmt.Errorf("a organização excede o limite de 10000 domínios")
}

func (c *Client) Targets(r *http.Request, id int) ([]Target, error) {
	targets := []Target{}
	for offset := 0; offset < 10000; offset += 100 {
		var data struct {
			Targets    []Target `json:"targets"`
			Pagination struct {
				Total JSONCount `json:"total"`
			} `json:"pagination"`
		}
		path := fmt.Sprintf("/public-resource/%d/targets?limit=100&offset=%d", id, offset)
		if err := c.Call(r.Context(), "GET", path, nil, &data); err != nil {
			return nil, err
		}
		targets = append(targets, data.Targets...)
		if len(targets) >= int(data.Pagination.Total) || len(data.Targets) == 0 {
			return targets, nil
		}
	}
	return nil, fmt.Errorf("o recurso excede o limite de 10000 destinos")
}

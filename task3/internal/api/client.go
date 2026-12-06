package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type remoteError struct {
	code    int
	message string
}

func (e *remoteError) Error() string { return e.message }

func Status(err error) int {
	var remote *remoteError
	if errors.As(err, &remote) {
		return remote.code
	}
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return http.StatusGatewayTimeout
	}
	return http.StatusServiceUnavailable
}

type Client struct {
	url  string
	http *http.Client
}

func NewClient(url string, timeout time.Duration) *Client {
	return &Client{url: strings.TrimRight(url, "/"), http: &http.Client{Timeout: timeout}}
}

func (c *Client) Do(ctx context.Context, method, path, kind string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.url+path, body)
	if err != nil {
		return nil, err
	}
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return res, nil
	}
	defer res.Body.Close()
	var f Failure
	if err := json.NewDecoder(res.Body).Decode(&f); err != nil || f.Message == "" {
		f.Message = "ошибка внутреннего сервиса"
	}
	return nil, &remoteError{code: res.StatusCode, message: f.Message}
}

func (c *Client) Decode(ctx context.Context, method, path, kind string, body io.Reader, result any) error {
	response, err := c.Do(ctx, method, path, kind, body)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return json.NewDecoder(response.Body).Decode(result)
}

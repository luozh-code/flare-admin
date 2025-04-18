package hclient

import (
	"net/http"
	"time"
)

func NewHttpClient() *http.Client {
	return &http.Client{
		Timeout:   3 * time.Second,
		Transport: http.DefaultTransport,
	}
}

package main

import (
	"net/http"
	"strings"
	"time"
)

type Checker struct {
	client *http.Client
}

func NewChecker() *Checker {
	return &Checker{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Checker) CheckLinks(links []string) []LinkResult {
	results := make([]LinkResult, len(links))
	
	for i, link := range links {
		results[i] = c.checkLink(link)
	}
	
	return results
}

func (c *Checker) checkLink(url string) LinkResult {
	checkURL := url
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		checkURL = "https://" + url
	}
	
	resp, err := c.client.Get(checkURL)
	if err != nil {
		return LinkResult{
			URL:    url,
			Status: "unavailable",
		}
	}
	defer resp.Body.Close()
	
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return LinkResult{
			URL:    url,
			Status: "available",
		}
	}
	
	return LinkResult{
		URL:    url,
		Status: "unavailable",
	}
}


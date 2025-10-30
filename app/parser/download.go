package parser

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func fetchJSON(url string) (map[string]interface{}, error) {
	resp, err := http.Get(url)
	if err != nil { return nil, err }
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, nil // Not found is not fatal, just signal none
	}
	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil { return nil, err }
	return result, nil
}

func download(url string) ([]byte, error) {
	const maxRetries = 4
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		resp, err := http.Get(url)
		if err != nil { lastErr = err; time.Sleep(time.Duration(i+1)*time.Second); continue }
		defer resp.Body.Close()
		if resp.StatusCode == 404 {
			return nil, nil // treat as empty
		}
		if resp.StatusCode != 200 {
			lastErr = err
			time.Sleep(time.Duration(i+1)*time.Second)
			continue
		}
		data, err := io.ReadAll(resp.Body)
		if err != nil { lastErr = err; continue }
		return data, nil
	}
	return nil, lastErr
}

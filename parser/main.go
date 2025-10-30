package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

const (
	BaseURL   = "https://api.changes.tg"
	StaticDir = "static"
	Concurrency = 8
)

type GiftResult struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Paths        map[string]string      `json:"paths"`
	GiftInfo     map[string]interface{} `json:"gift_info"`
	Models       []ModelResult          `json:"models"`
	Symbols      []SymbolResult         `json:"symbols"`
	Backdrops    []BackdropResult       `json:"backdrops"`
	Original     map[string]string      `json:"original"`
	ModelsQuery  string                 `json:"models_query_variant"`
	SymbolsQuery string                 `json:"symbols_query_variant"`
	BackdropsQ   string                 `json:"backdrops_query_variant"`
}

type ModelResult struct {
	Orig  map[string]interface{} `json:"orig"`
	Key   string                 `json:"key"`
	Info  map[string]interface{} `json:"info"`
	Files map[string]string      `json:"files"`
}

type SymbolResult ModelResult

type BackdropResult struct {
	File string                 `json:"file"`
	Info map[string]interface{} `json:"info"`
}

func fetchIDs() (map[string]string, error) {
	resp, err := http.Get(BaseURL + "/ids")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var ids map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil {
		return nil, err
	}
	return ids, nil
}

func main() {
	ids, err := fetchIDs()
	if err != nil {
		log.Fatal(err)
	}
	var results []GiftResult
	var mu sync.Mutex
	wg := sync.WaitGroup{}
	sem := make(chan struct{}, Concurrency)
	os.MkdirAll(StaticDir, 0755)

	for id, name := range ids {
		wg.Add(1)
		go func(gid, gname string) {
			defer wg.Done()
			sem <- struct{}{}
			res, err := processGift(gid, gname)
			<-sem
			if err != nil {
				log.Println(gid, gname, "ERROR:", err)
				return
			}
			mu.Lock()
			results = append(results, res)
			mu.Unlock()
		}(id, name)
	}
	wg.Wait()
	_ = saveJSON(filepath.Join(StaticDir, "gifts.json"), results)
}

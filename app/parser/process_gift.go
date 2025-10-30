package parser

import (
    "context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
)

// ProcessGift парсит один подарок и при наличии saver пишет запись в каталог БД
func ProcessGift(ctx context.Context, saver CatalogSaver, giftID, giftName string) (GiftResult, error) {
	giftDir := filepath.Join(StaticDir, slugify(giftName))
	if err := ensureDir(giftDir); err != nil {return GiftResult{}, err}

	result := GiftResult{
		ID: giftID, Name: giftName,
		Paths: map[string]string{"root": giftDir},
	}
	variants := generateGiftVariants(giftID, giftName)

	// Info
	var giftInfo map[string]interface{}
	var usedVariant string
	for _, v := range variants {
		info, _ := fetchJSON(fmt.Sprintf("%s/gift/%s", BaseURL, v))
		if info != nil {
			giftInfo = info
			usedVariant = v
			break
		}
	}
	if usedVariant == "" {usedVariant = variants[0]}
	result.GiftInfo = giftInfo

    // upsert в каталог (минимальная запись), если передан saver
    if saver != nil {
        _ = saver.UpsertCatalogGift(ctx, giftID, giftName)
    }

	// Models
	modelsList, modelsVariant := fetchListWithVariants("models", variants)
	modelDir := filepath.Join(giftDir, "model")
	_ = ensureDir(modelDir)
	var modelsData []ModelResult
	for _, m := range modelsList {
		key := pickKey(m)
		keyVars := generateKeyVariants(key)
		if id, ok := m["id"]; ok {keyVars = append([]string{fmt.Sprintf("%v", id)}, keyVars...)}
		for _, kv := range keyVars {
			info, _ := fetchJSON(fmt.Sprintf("%s/model/%s/%s/info", BaseURL, urlEscape(modelsVariant), urlEscape(kv)))
			if info != nil {
				files := map[string]string{}
				for _, ext := range []string{"tgs","json","png"} {
					base := fmt.Sprintf("%s/model/%s/%s.%s", BaseURL, urlEscape(modelsVariant), urlEscape(kv), ext)
					path := filepath.Join(modelDir, slugify(kv)+"."+ext)
					data, _ := download(base)
					if data != nil {_ = saveFile(path, data); files[ext] = path}
				}
				modelsData = append(modelsData, ModelResult{Orig:m,Key:kv, Info:info, Files:files})
				break
			}
		}
	}
	result.Models = modelsData
	result.ModelsQuery = modelsVariant

	// Original
	origDir := filepath.Join(giftDir, "original")
	_ = ensureDir(origDir)
	files := map[string]string{}
	for _, ext := range []string{"tgs","json","png"} {
		base := fmt.Sprintf("%s/original/%s.%s", BaseURL, urlEscape(usedVariant), ext)
		path := filepath.Join(origDir, slugify(usedVariant)+"."+ext)
		data, _ := download(base)
		if data != nil {_ = saveFile(path, data); files[ext] = path}
	}
	result.Original = files

	// Symbols
	symList, symVariant := fetchListWithVariants("symbols", variants)
	symDir := filepath.Join(giftDir, "symbol")
	_ = ensureDir(symDir)
	var symbolsData []SymbolResult
	for _, s := range symList {
		key := pickKey(s)
		keyVars := generateKeyVariants(key)
		if id, ok := s["id"]; ok {keyVars = append([]string{fmt.Sprintf("%v", id)}, keyVars...)}
		for _, kv := range keyVars {
			info, _ := fetchJSON(fmt.Sprintf("%s/symbol/%s/%s/info", BaseURL, urlEscape(symVariant), urlEscape(kv)))
			if info != nil {
				files := map[string]string{}
				for _, ext := range []string{"tgs","json","png"} {
					base := fmt.Sprintf("%s/symbol/%s/%s.%s", BaseURL, urlEscape(symVariant), urlEscape(kv), ext)
					path := filepath.Join(symDir, slugify(kv)+"."+ext)
					data, _ := download(base)
					if data != nil {_ = saveFile(path, data); files[ext] = path}
				}
				symbolsData = append(symbolsData, SymbolResult{Orig:s,Key:kv, Info:info, Files:files})
				break
			}
		}
	}
	result.Symbols = symbolsData
	result.SymbolsQuery = symVariant

	// Backdrops (упрощённо, только скачивание json)
	bdDir := filepath.Join(giftDir, "backdrop")
	_ = ensureDir(bdDir)
	var backdrops []BackdropResult
	url := fmt.Sprintf("%s/backdrops/%s", BaseURL, urlEscape(giftName))
	bdData, _ := fetchList(url)
	for _, item := range bdData {
		bdName := "backdrop.json"
		if n, ok := item["name"].(string); ok {bdName = slugify(n)+".json"}
		bdPath := filepath.Join(bdDir, bdName)
		_ = saveJSON(bdPath, item)
		backdrops = append(backdrops, BackdropResult{File:bdPath, Info:item})
	}
	result.Backdrops = backdrops
	result.BackdropsQ = giftName
	_ = saveJSON(filepath.Join(giftDir, "info.json"), result)
	result.Paths["info_json"] = filepath.Join(giftDir, "info.json")
    return result, nil
}

// вспомогательные:
func pickKey(m map[string]interface{}) string {
	for _, k := range []string{"name","id","model","backdrop","symbol","pattern"} {
		if v, ok := m[k]; ok && v != nil && fmt.Sprintf("%v", v) != "" {
			return fmt.Sprintf("%v", v)
		}
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func generateKeyVariants(key string) []string {
	base := key
	set := map[string]struct{}{
		base: {}, strings.ToLower(base): {},
		strings.ReplaceAll(base, " ", ""): {}, strings.ReplaceAll(base, " ", "_"): {},
		strings.ReplaceAll(base, " ", "-"): {}, strings.ToLower(strings.ReplaceAll(base, " ", "")): {},
		strings.ToLower(strings.ReplaceAll(base, " ", "_")): {}, strings.ToLower(strings.ReplaceAll(base, " ", "-")): {}, slugify(base): {},
	}
	out := make([]string,0,len(set))
	for v := range set {out = append(out, v)}
	return out
}

func fetchListWithVariants(kind string, variants []string) ([]map[string]interface{}, string) {
	for _, v := range variants {
		url := fmt.Sprintf("%s/%s/%s?sorted", BaseURL, kind, urlEscape(v))
		list, _ := fetchList(url)
		if len(list) > 0 {
			return list, v
		}
	}
	return nil, variants[0]
}

func fetchList(url string) ([]map[string]interface{}, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, nil
	}
	var data []map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&data)
	return data, nil
}

func urlEscape(s string) string {
	return strings.ReplaceAll(s, " ", "%20")
}

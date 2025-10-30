package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func slugify(s string) string {
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = strings.ToLower(s)
	s = re.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	return s
}

func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

func saveJSON(path string, v interface{}) error {
	if err := ensureDir(filepath.Dir(path)); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func saveFile(path string, data []byte) error {
	if err := ensureDir(filepath.Dir(path)); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func generateGiftVariants(id, name string) []string {
	nameLow := strings.ToLower(name)
	set := map[string]struct{}{
		id:                      {},
		name:                    {},
		nameLow:                 {},
		strings.ReplaceAll(nameLow, " ", ""):  {},
		strings.ReplaceAll(nameLow, " ", "_"): {},
		strings.ReplaceAll(nameLow, " ", "-"): {},
		strings.ReplaceAll(name, " ", ""):     {},
		strings.ReplaceAll(name, " ", "_"):    {},
		strings.ReplaceAll(name, " ", "-"):    {},
		slugify(name):            {},
	}
	out := make([]string, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	return out
}

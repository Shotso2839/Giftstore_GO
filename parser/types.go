package parser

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

package handlers

import (
    "context"
    "encoding/json"
    "net/http"
    "strconv"
    "sync"
    "time"

    "go_giftstore2/app/db"
    "go_giftstore2/app/parser"
    "go_giftstore2/app/repositories"
    "github.com/go-chi/chi/v5"
)

func AdminRoutes(mongoStore *db.MongoStore) http.Handler {
    r := chi.NewRouter()

    r.Post("/parse", func(w http.ResponseWriter, r *http.Request) {
        // optional ?limit= to cap number of gifts for quick test
        limit := 0
        if v := r.URL.Query().Get("limit"); v != "" {
            // ignore err: if bad value, treat as 0 (no limit)
            if n, err := strconv.Atoi(v); err == nil { limit = n }
        }

        // fetch ids map
        resp, err := http.Get(parser.BaseURL + "/ids")
        if err != nil { w.WriteHeader(http.StatusBadGateway); w.Write([]byte(`{"error":"ids fetch"}`)); return }
        defer resp.Body.Close()
        var ids map[string]string
        if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil { w.WriteHeader(http.StatusBadGateway); w.Write([]byte(`{"error":"ids decode"}`)); return }

        saver := repositories.NewCatalogRepository(mongoStore)
        ctx := r.Context()

        // simple parallelism
        sem := make(chan struct{}, 6)
        var wg sync.WaitGroup
        count := 0
        for id, name := range ids {
            if limit > 0 && count >= limit { break }
            count++
            wg.Add(1)
            sem <- struct{}{}
            go func(gid, gname string) {
                defer wg.Done()
                defer func(){ <-sem }()
                cctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
                defer cancel()
                _, _ = parser.ProcessGift(cctx, saver, gid, gname)
            }(id, name)
        }
        go func(){ wg.Wait(); close(sem) }()

        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status":"started","scheduled":` + strconv.Itoa(count) + `}`))
    })

    // Legacy-compatible endpoint: POST /parse-gifts
    // Synchronously parses and returns items_processed and static_dir
    r.Post("/parse-gifts", func(w http.ResponseWriter, r *http.Request) {
        limit := 0
        if v := r.URL.Query().Get("limit"); v != "" {
            if n, err := strconv.Atoi(v); err == nil { limit = n }
        }

        resp, err := http.Get(parser.BaseURL + "/ids")
        if err != nil { w.WriteHeader(http.StatusBadGateway); w.Write([]byte(`{"error":"ids fetch"}`)); return }
        defer resp.Body.Close()
        var ids map[string]string
        if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil { w.WriteHeader(http.StatusBadGateway); w.Write([]byte(`{"error":"ids decode"}`)); return }

        saver := repositories.NewCatalogRepository(mongoStore)
        ctx := r.Context()
        processed := 0

        // simple bounded parallelism with wait for completion
        sem := make(chan struct{}, 6)
        var wg sync.WaitGroup
        for id, name := range ids {
            if limit > 0 && processed >= limit { break }
            processed++
            wg.Add(1)
            sem <- struct{}{}
            go func(gid, gname string) {
                defer wg.Done()
                defer func(){ <-sem }()
                cctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
                defer cancel()
                _, _ = parser.ProcessGift(cctx, saver, gid, gname)
            }(id, name)
        }
        wg.Wait()

        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status":"success","items_processed":` + strconv.Itoa(processed) + `,"static_dir":"` + parser.StaticDir + `"}`))
    })

    return r
}



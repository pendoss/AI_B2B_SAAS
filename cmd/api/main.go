// Command api is the ai-b2b-saas HTTP service — a starter calculator. Extend it
// with new commits; merge to main to release to prod, or release a branch to
// staging via the release-staging action.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/calc"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot) // корневая ручка — её видно на проде
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("service_up 1\n"))
	})
	mux.HandleFunc("/calc", handleCalc)

	addr := ":" + envOr("PORT", "8080")
	log.Printf("ai-b2b-saas listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// handleRoot serves a simple landing page so the deployed URL shows something.
// Only the exact "/" path; other unknown paths get 404.
func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	svc := envOr("SERVICE_NAME", "ai-b2b-saas")
	env := envOr("ENV", "local")
	version := envOr("VERSION", "dev")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>%s</title>
<body style="font-family:system-ui;max-width:32rem;margin:4rem auto">
<h1>%s</h1>
<p>Сервис на платформе larek.tech.</p>
<ul>
<li>env: <b>%s</b></li>
<li>version: <b>%s</b></li>
</ul>
<p>Пример ручки: <code>GET /calc?op=add&amp;a=2&amp;b=3</code></p>
</body>`, svc, svc, env, version)
}

// handleCalc evaluates GET /calc?op=add&a=2&b=3 → {"op":"add","a":2,"b":3,"result":5}.
func handleCalc(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	a, errA := strconv.ParseFloat(q.Get("a"), 64)
	b, errB := strconv.ParseFloat(q.Get("b"), 64)
	if errA != nil || errB != nil {
		http.Error(w, "a and b must be numbers", http.StatusBadRequest)
		return
	}
	res, err := calc.Eval(q.Get("op"), a, b)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"op": q.Get("op"), "a": a, "b": b, "result": res})
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

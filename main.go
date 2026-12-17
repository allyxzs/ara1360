package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1360", versao)
	case "demo":
		fmt.Print(demoText())
	case "grafico":
		svg := graficoSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fatal(err)
			}
		} else {
			fmt.Print(svg)
		}
	case "curate":
		if len(args) < 2 {
			fatal(fmt.Errorf("usage: ara1360 curate <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fatal(err)
		}
		dishes, err := parseDishes(data)
		if err != nil {
			fatal(err)
		}
		c := curate(dishes)
		fmt.Printf("Collection: %d dishes · %d regions · diversity %.1f/100\n", c.Total, len(c.Regions), c.Diversity)
		for _, d := range c.Exhibition {
			fmt.Println("-", contextLine(d))
		}
		fmt.Printf("Regional gaps: %v\n", c.Gaps)
	case "serve":
		serve()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\nusage: ara1360 [demo|curate <file.json>|grafico [path]|serve|--version] [--lang en|pt|es]\n", cmd)
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1360", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, curate(demoDishes()))
	})
	mux.HandleFunc("/api/curate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		data, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		dishes, err := parseDishes(data)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, curate(dishes))
	})
	return mux
}

func serve() {
	addr := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 1360 Regional Culinary Curator at http://%s\n", addr)
	if err := http.ListenAndServe(addr, handler()); err != nil {
		fatal(err)
	}
}

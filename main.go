package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	port := flag.Int("port", 3748, "服务器端口")
	flag.Parse()

	err := InitDB()
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer CloseDB()

	fmt.Printf("数据库初始化成功\n")

	mux := http.NewServeMux()

	workDir, _ := os.Getwd()
	indexFile := filepath.Join(workDir, "index.html")

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, indexFile)
			return
		}
		if _, err := os.Stat(filepath.Join(workDir, r.URL.Path)); err == nil {
			http.ServeFile(w, r, filepath.Join(workDir, r.URL.Path))
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/api/teams", corsMiddleware(TeamsHandler))
	mux.HandleFunc("/api/teams/", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if len(path) > len("/api/teams/") {
			rest := path[len("/api/teams/"):]
			if rest != "" {
				parts := strings.Split(rest, "/")
				if len(parts) == 2 && parts[1] == "record" {
					TeamRecordHandler(w, r)
					return
				}
			}
		}
		TeamHandler(w, r)
	}))

	mux.HandleFunc("/api/matches", corsMiddleware(MatchesHandler))
	mux.HandleFunc("/api/matches/", corsMiddleware(MatchHandler))

	mux.HandleFunc("/api/standings", corsMiddleware(StandingsHandler))

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("服务器启动在 http://localhost:%d\n", *port)
	log.Fatal(http.ListenAndServe(addr, mux))
}

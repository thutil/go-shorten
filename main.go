package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"net/url"

	_ "modernc.org/sqlite"
)

//go:embed templates/index.tmpl
var indexHTML string

type PageData struct {
	ShortURL     string
	ShortURLJSON template.JS
}

var db *sql.DB
var tmpl *template.Template

func initDB() {
	var err error
	db, err = sql.Open("sqlite", "./urls.db")
	if err != nil {
		log.Fatal(err)
	}

	createTableQuery := `
	CREATE TABLE IF NOT EXISTS urls (
id TEXT PRIMARY KEY,
original_url TEXT NOT NULL
);`
	_, err = db.Exec(createTableQuery)
	if err != nil {
		log.Fatal("สร้างตารางไม่สำเร็จ:", err)
	}
}

func generateID() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func saveURL(originalURL string) string {
	id := generateID()
	_, err := db.Exec("INSERT INTO urls (id, original_url) VALUES (?, ?)", id, originalURL)
	if err != nil {
		log.Println("บันทึกข้อมูลไม่สำเร็จ:", err)
	}
	return id
}

func getURL(id string) (string, bool) {
	var originalURL string
	err := db.QueryRow("SELECT original_url FROM urls WHERE id = ?", id).Scan(&originalURL)
	if err != nil {
		return "", false
	}
	return originalURL, true
}

func main() {
	initDB()
	defer db.Close()

	var err error
	tmpl, err = template.New("index.tmpl").Parse(indexHTML)
	if err != nil {
		log.Fatal("โหลด template ไม่สำเร็จ:", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			data := PageData{}
			if id := r.URL.Query().Get("id"); id != "" {
				scheme := "http"
				if r.TLS != nil {
					scheme = "https"
				}
				shortURL := fmt.Sprintf("%s://%s/%s", scheme, r.Host, id)
				data.ShortURL = shortURL
				j, _ := json.Marshal(shortURL)
				data.ShortURLJSON = template.JS(j)
			}
			tmpl.Execute(w, data)
			return
		}
		id := r.URL.Path[1:]
		if originalURL, ok := getURL(id); ok {
			http.Redirect(w, r, originalURL, http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})

	http.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			rawURL := r.FormValue("url")
			parsed, err := url.Parse(rawURL)
			if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
				id := saveURL(rawURL)
				http.Redirect(w, r, "/?id="+id, http.StatusSeeOther)
				return
			}
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	fmt.Println("Server http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Error: %s\n", err)
	}
}

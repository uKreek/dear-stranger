package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Note struct {
	ID        int    `json:"id"`
	Category  string `json:"category"`
	Content   string `json:"content"`
	Author    string `json:"author"`
	CreatedAt string `json:"created_at"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("mysql", "./diary.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDB()

	http.HandleFunc("/api/notes", handleNotes)

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	fmt.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func initDB() {
	query := `
	CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		category TEXT NOT NULL,
		content TEXT NOT NULL,
		author TEXT DEFAULT 'незнакомец',
		created_at TEXT DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	}
}

func handleNotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		category := r.URL.Query().Get("category")
		if category == "" {
			http.Error(w, `{"error": "Категория не указана"}`, http.StatusBadRequest)
			return
		}

		notes, err := getNotesByCategory(category)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(notes)

	case http.MethodPost:
		var n Note
		err := json.NewDecoder(r.Body).Decode(&n)
		if err != nil {
			http.Error(w, `{"error": "Неверный формат JSON"}`, http.StatusBadRequest)
			return
		}

		n.Category = strings.ToLower(strings.TrimSpace(n.Category))
		if n.Category != "poetry" && n.Category != "dreams" && n.Category != "discoveries" && n.Category != "prayers" {
			http.Error(w, `{"error": "Недопустимая категория блокнота"}`, http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(n.Content) == "" {
			http.Error(w, `{"error": "Текст не может быть пустым"}`, http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(n.Author) == "" {
			n.Author = "незнакомец"
		}

		err = saveNote(n)
		if err != nil {
			http.Error(w, `{"error": "Ошибка сохранения в базу данных"}`, http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"status": "сохранено навечно"}`))

	default:
		http.Error(w, `{"error": "Метод не поддерживается"}`, http.StatusMethodNotAllowed)
	}
}

func getNotesByCategory(category string) ([]Note, error) {
	rows, err := db.Query("SELECT id, category, content, author, created_at FROM notes WHERE category = ? ORDER BY id ASC LIMIT 200", category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		var dbTime string

		err := rows.Scan(&n.ID, &n.Category, &n.Content, &n.Author, &dbTime)
		if err != nil {
			return nil, err
		}

		dbTime = strings.ReplaceAll(dbTime, "T", " ")
		dbTime = strings.ReplaceAll(dbTime, "Z", "")

		if strings.Contains(dbTime, ".") {
			dbTime = strings.Split(dbTime, ".")[0]
		}

		parsedTime, err := time.Parse("2006-01-02 15:04:05", dbTime)
		if err != nil {
			n.CreatedAt = dbTime
		} else {
			n.CreatedAt = parsedTime.Format("15:04 02.01.06")
		}

		notes = append(notes, n)
	}
	return notes, nil
}

func saveNote(n Note) error {
	_, err := db.Exec("INSERT INTO notes (category, content, author) VALUES (?, ?, ?)", n.Category, n.Content, n.Author)
	return err
}

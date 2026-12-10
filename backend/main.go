package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	Country         string  `json:"country"`
	IP              string  `json:"ip"`
	Hoster          string  `json:"hoster"`
	PaymentDate     string  `json:"payment_date"` // YYYY-MM-DD
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	DaysLeft        int     `json:"days_left"`
}

var db *pgxpool.Pool

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	var err error
	ctx := context.Background()
	db, err = pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer db.Close()

	if err := initDB(ctx); err != nil {
		log.Fatalf("DB init failed: %v", err)
	}

	// Запуск фонового воркера уведомлений ntfy
	go startNotifierWorker()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/servers", handleGetServers)
	mux.HandleFunc("POST /api/servers", handleCreateServer)
	mux.HandleFunc("PUT /api/servers/{id}", handleUpdateServer)
	mux.HandleFunc("POST /api/servers/{id}/renew", handleRenewServer)
	mux.HandleFunc("DELETE /api/servers/{id}", handleDeleteServer)
	mux.HandleFunc("POST /api/test-ntfy", handleTestNtfy)

	log.Println("Backend started on :8080")
	if err := http.ListenAndServe(":8080", corsMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}

func initDB(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS vps_servers (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		country TEXT NOT NULL,
		ip TEXT NOT NULL,
		hoster TEXT NOT NULL,
		payment_date DATE NOT NULL,
		amount NUMERIC(10, 2) NOT NULL,
		currency TEXT NOT NULL DEFAULT 'RUB',
		last_notified DATE
	);`
	_, err := db.Exec(ctx, query)
	return err
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleGetServers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(r.Context(), `
		SELECT id, name, country, ip, hoster, TO_CHAR(payment_date, 'YYYY-MM-DD'), amount, currency
		FROM vps_servers
		ORDER BY payment_date ASC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var servers []Server
	today := time.Now().Truncate(24 * time.Hour)

	for rows.Next() {
		var s Server
		if err := rows.Scan(&s.ID, &s.Name, &s.Country, &s.IP, &s.Hoster, &s.PaymentDate, &s.Amount, &s.Currency); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if t, err := time.Parse("2006-01-02", s.PaymentDate); err == nil {
			s.DaysLeft = int(t.Sub(today).Hours() / 24)
		}
		servers = append(servers, s)
	}
	if servers == nil {
		servers = []Server{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(servers)
}

func handleCreateServer(w http.ResponseWriter, r *http.Request) {
	var s Server
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.Currency == "" {
		s.Currency = "RUB"
	}

	err := db.QueryRow(r.Context(), `
		INSERT INTO vps_servers (name, country, ip, hoster, payment_date, amount, currency)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, s.Name, s.Country, s.IP, s.Hoster, s.PaymentDate, s.Amount, s.Currency).Scan(&s.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(s)
}

func handleUpdateServer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var s Server
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = db.Exec(r.Context(), `
		UPDATE vps_servers
		SET name=$1, country=$2, ip=$3, hoster=$4, payment_date=$5, amount=$6, currency=$7, last_notified=NULL
		WHERE id=$8
	`, s.Name, s.Country, s.IP, s.Hoster, s.PaymentDate, s.Amount, s.Currency, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Продлить оплату на 1 месяц в один клик
func handleRenewServer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	_, err = db.Exec(r.Context(), `
		UPDATE vps_servers
		SET payment_date = payment_date + INTERVAL '1 month', last_notified = NULL
		WHERE id = $1
	`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func handleDeleteServer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	_, err = db.Exec(r.Context(), `DELETE FROM vps_servers WHERE id = $1`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handleTestNtfy(w http.ResponseWriter, r *http.Request) {
	if err := sendNtfy("Тест уведомлений VPS Tracker", "Связь с ntfy настроена успешно!"); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func startNotifierWorker() {
	checkAndNotify()
	ticker := time.NewTicker(1 * time.Hour)
	for range ticker.C {
		checkAndNotify()
	}
}

func checkAndNotify() {
	ntfyURL := os.Getenv("NTFY_URL")
	if ntfyURL == "" {
		return
	}

	daysThreshold := 3
	if v, err := strconv.Atoi(os.Getenv("NOTIFY_DAYS_BEFORE")); err == nil && v > 0 {
		daysThreshold = v
	}

	ctx := context.Background()
	rows, err := db.Query(ctx, `
		SELECT id, name, hoster, ip, TO_CHAR(payment_date, 'YYYY-MM-DD'), amount, currency,
		       (payment_date - CURRENT_DATE) AS days_left
		FROM vps_servers
		WHERE (payment_date - CURRENT_DATE) <= $1
		  AND (last_notified IS NULL OR last_notified < CURRENT_DATE)
	`, daysThreshold)
	if err != nil {
		log.Printf("Notifier query error: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id, daysLeft int
		var name, hoster, ip, payDate, currency string
		var amount float64
		if err := rows.Scan(&id, &name, &hoster, &ip, &payDate, &amount, &currency, &daysLeft); err != nil {
			continue
		}

		statusText := fmt.Sprintf("через %d дн.", daysLeft)
		if daysLeft == 0 {
			statusText = "СЕГОДНЯ"
		} else if daysLeft < 0 {
			statusText = fmt.Sprintf("ПРОСРОЧЕНО на %d дн.", -daysLeft)
		}

		title := fmt.Sprintf("Оплата VPS: %s (%s)", name, statusText)
		msg := fmt.Sprintf("Хостер: %s\nIP: %s\nДата: %s\nСумма: %.2f %s", hoster, ip, payDate, amount, currency)

		if err := sendNtfy(title, msg); err != nil {
			log.Printf("Failed to send ntfy for server %d: %v", id, err)
			continue
		}

		_, _ = db.Exec(ctx, `UPDATE vps_servers SET last_notified = CURRENT_DATE WHERE id = $1`, id)
	}
}

func sendNtfy(title, message string) error {
	ntfyURL := os.Getenv("NTFY_URL")
	if ntfyURL == "" {
		return fmt.Errorf("NTFY_URL not set")
	}

	req, err := http.NewRequest(http.MethodPost, ntfyURL, bytes.NewBufferString(message))
	if err != nil {
		return err
	}
	req.Header.Set("Title", title)
	req.Header.Set("Priority", "high")
	req.Header.Set("Tags", "server,moneybag")

	if token := os.Getenv("NTFY_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy returned status %d", resp.StatusCode)
	}
	return nil
}

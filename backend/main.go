package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type VPS struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Country      string  `json:"country"`
	IP           string  `json:"ip"`
	Hoster       string  `json:"hoster"`
	PaymentDate  string  `json:"payment_date"` // YYYY-MM-DD
	Amount       float64 `json:"amount"`
	LastNotified string  `json:"-"`
}

var db *sql.DB

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	for i := 0; i < 30; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("waiting for db: %v", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal("db unreachable: ", err)
	}

	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS vps (
		id            SERIAL PRIMARY KEY,
		name          TEXT NOT NULL,
		country       TEXT NOT NULL,
		ip            TEXT NOT NULL,
		hoster        TEXT NOT NULL,
		payment_date  DATE NOT NULL,
		amount        NUMERIC(12,2) NOT NULL,
		last_notified DATE
	)`); err != nil {
		log.Fatal(err)
	}

	go scheduler()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/vps", handleVPS)
	mux.HandleFunc("/api/vps/", handleVPSByID)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("backend listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func scanVPS(rows *sql.Rows) (VPS, error) {
	var v VPS
	var pay time.Time
	var last sql.NullTime
	if err := rows.Scan(&v.ID, &v.Name, &v.Country, &v.IP, &v.Hoster, &pay, &v.Amount, &last); err != nil {
		return v, err
	}
	v.PaymentDate = pay.Format("2006-01-02")
	if last.Valid {
		v.LastNotified = last.Time.Format("2006-01-02")
	}
	return v, nil
}

func handleVPS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(`SELECT id, name, country, ip, hoster, payment_date, amount, last_notified
			FROM vps ORDER BY payment_date`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		list := []VPS{}
		for rows.Next() {
			v, err := scanVPS(rows)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			list = append(list, v)
		}
		_ = json.NewEncoder(w).Encode(list)

	case http.MethodPost:
		var v VPS
		if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		err := db.QueryRow(`INSERT INTO vps (name, country, ip, hoster, payment_date, amount)
			VALUES ($1,$2,$3,$4,$5::date,$6) RETURNING id`,
			v.Name, v.Country, v.IP, v.Hoster, v.PaymentDate, v.Amount).Scan(&v.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(v)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleVPSByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/api/vps/"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var v VPS
		if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		res, err := db.Exec(`UPDATE vps SET name=$1, country=$2, ip=$3, hoster=$4,
			payment_date=$5::date, amount=$6 WHERE id=$7`,
			v.Name, v.Country, v.IP, v.Hoster, v.PaymentDate, v.Amount, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		v.ID = id
		_ = json.NewEncoder(w).Encode(v)

	case http.MethodDelete:
		if _, err := db.Exec(`DELETE FROM vps WHERE id=$1`, id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func scheduler() {
	warnDays := 3
	if v := os.Getenv("WARN_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			warnDays = n
		}
	}
	ntfyURL := os.Getenv("NTFY_URL")
	if ntfyURL == "" {
		ntfyURL = "http://ntfy:80"
	}
	topic := os.Getenv("NTFY_TOPIC")
	token := os.Getenv("NTFY_TOKEN")
	if topic == "" {
		log.Println("NTFY_TOPIC not set — notifications disabled")
	}

	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	checkPayments(warnDays, ntfyURL, topic, token)
	for range ticker.C {
		checkPayments(warnDays, ntfyURL, topic, token)
	}
}

func checkPayments(warnDays int, ntfyURL, topic, token string) {
	if topic == "" {
		return
	}
	today := time.Now().Format("2006-01-02")
	rows, err := db.Query(`SELECT id, name, country, ip, hoster, payment_date, amount, last_notified FROM vps`)
	if err != nil {
		log.Println("DB error:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		v, err := scanVPS(rows)
		if err != nil {
			continue
		}
		payDate, err := time.Parse("2006-01-02", v.PaymentDate)
		if err != nil {
			continue
		}
		daysLeft := int(time.Until(payDate).Hours() / 24)
		if daysLeft < 0 {
			daysLeft = 0
		}
		if daysLeft <= warnDays && v.LastNotified != today {
			msg := fmt.Sprintf("VPS «%s» (%s, %s) — оплата %s, %.2f. Осталось дней: %d",
				v.Name, v.Country, v.IP, v.PaymentDate, v.Amount, daysLeft)
			if err := sendNtfy(ntfyURL, topic, token, msg); err != nil {
				log.Printf("ntfy error for VPS %d: %v", v.ID, err)
			} else {
				_, _ = db.Exec(`UPDATE vps SET last_notified=$1::date WHERE id=$2`, today, v.ID)
				log.Printf("notification sent for VPS %d", v.ID)
			}
		}
	}
}

func sendNtfy(baseURL, topic, token, message string) error {
	url := fmt.Sprintf("%s/%s", strings.TrimRight(baseURL, "/"), topic)
	req, err := http.NewRequest("POST", url, strings.NewReader(message))
	if err != nil {
		return err
	}
	req.Header.Set("Title", "VPS payment reminder")
	req.Header.Set("Priority", "high")
	req.Header.Set("Tags", "warning,money")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy returned %d", resp.StatusCode)
	}
	return nil
}

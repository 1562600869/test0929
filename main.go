package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Member struct {
	ID         int     `json:"id"`
	Nickname   string  `json:"nickname"`
	Phone      string  `json:"phone"`
	Balance    float64 `json:"balance"`
	MemberType string  `json:"member_type"`
	LowBalance bool    `json:"low_balance"`
}

type Class struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Coach     string    `json:"coach"`
	DateTime  time.Time `json:"date_time"`
	Type      string    `json:"type"`
	MaxPeople int       `json:"max_people"`
	Booked    int       `json:"booked"`
}

type Booking struct {
	ID         int       `json:"id"`
	MemberID   int       `json:"member_id"`
	MemberName string    `json:"member_name"`
	ClassID    int       `json:"class_id"`
	ClassName  string    `json:"class_name"`
	Status     string    `json:"status"`
	CreateTime time.Time `json:"create_time"`
}

var db *sql.DB

var validMemberTypes = map[string]bool{"按次": true, "月卡": true, "年卡": true}
var validClassTypes = map[string]bool{"基础": true, "流瑜伽": true, "阴瑜伽": true, "热瑜伽": true, "私教": true}

func validateMemberType(mt string) bool {
	return validMemberTypes[mt]
}

func validateClassType(ct string) bool {
	return validClassTypes[ct]
}

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./yoga.db")
	if err != nil {
		return err
	}

	createTables := `
	CREATE TABLE IF NOT EXISTS members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		phone TEXT UNIQUE NOT NULL,
		balance REAL DEFAULT 0,
		member_type TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS classes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		coach TEXT NOT NULL,
		date_time DATETIME NOT NULL,
		type TEXT NOT NULL,
		max_people INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS bookings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		member_id INTEGER NOT NULL,
		class_id INTEGER NOT NULL,
		status TEXT NOT NULL DEFAULT 'booked',
		create_time DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (member_id) REFERENCES members(id),
		FOREIGN KEY (class_id) REFERENCES classes(id)
	);
	`
	_, err = db.Exec(createTables)
	return err
}

func createMember(w http.ResponseWriter, r *http.Request) {
	var m Member
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !validateMemberType(m.MemberType) {
		http.Error(w, "无效的会员类型，只能是：按次、月卡、年卡", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO members (nickname, phone, balance, member_type) VALUES (?, ?, ?, ?)",
		m.Nickname, m.Phone, m.Balance, m.MemberType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	m.ID = int(id)
	m.LowBalance = m.Balance <= 3
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func getMembers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, nickname, phone, balance, member_type FROM members ORDER BY id DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	members := []Member{}
	for rows.Next() {
		var m Member
		rows.Scan(&m.ID, &m.Nickname, &m.Phone, &m.Balance, &m.MemberType)
		m.LowBalance = m.Balance <= 3
		members = append(members, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(members)
}

func updateMember(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/members/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var m Member
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !validateMemberType(m.MemberType) {
		http.Error(w, "无效的会员类型，只能是：按次、月卡、年卡", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE members SET nickname=?, phone=?, balance=?, member_type=? WHERE id=?",
		m.Nickname, m.Phone, m.Balance, m.MemberType, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	m.ID = id
	m.LowBalance = m.Balance <= 3
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func deleteMember(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/members/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("DELETE FROM members WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func createClass(w http.ResponseWriter, r *http.Request) {
	var c Class
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !validateClassType(c.Type) {
		http.Error(w, "无效的课程类型，只能是：基础、流瑜伽、阴瑜伽、热瑜伽、私教", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO classes (name, coach, date_time, type, max_people) VALUES (?, ?, ?, ?, ?)",
		c.Name, c.Coach, c.DateTime, c.Type, c.MaxPeople)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	c.ID = int(id)
	c.Booked = 0
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func getClasses(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT c.id, c.name, c.coach, c.date_time, c.type, c.max_people,
		       COUNT(b.id) as booked
		FROM classes c
		LEFT JOIN bookings b ON c.id = b.class_id AND b.status = 'booked'
		GROUP BY c.id
		ORDER BY c.date_time DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	classes := []Class{}
	for rows.Next() {
		var c Class
		var dt string
		rows.Scan(&c.ID, &c.Name, &c.Coach, &dt, &c.Type, &c.MaxPeople, &c.Booked)
		c.DateTime, _ = time.Parse(time.RFC3339, dt)
		classes = append(classes, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(classes)
}

func updateClass(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/classes/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var c Class
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !validateClassType(c.Type) {
		http.Error(w, "无效的课程类型，只能是：基础、流瑜伽、阴瑜伽、热瑜伽、私教", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE classes SET name=?, coach=?, date_time=?, type=?, max_people=? WHERE id=?",
		c.Name, c.Coach, c.DateTime, c.Type, c.MaxPeople, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	c.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func deleteClass(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/classes/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("DELETE FROM classes WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func createBooking(w http.ResponseWriter, r *http.Request) {
	var b Booking
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var memberType string
	err = tx.QueryRow("SELECT member_type FROM members WHERE id=?", b.MemberID).Scan(&memberType)
	if err != nil {
		http.Error(w, "Member not found", http.StatusBadRequest)
		return
	}

	var booked int
	var maxPeople int
	err = tx.QueryRow(`
		SELECT COUNT(b.id), c.max_people 
		FROM classes c 
		LEFT JOIN bookings b ON c.id = b.class_id AND b.status = 'booked'
		WHERE c.id = ?
	`, b.ClassID).Scan(&booked, &maxPeople)
	if err != nil {
		http.Error(w, "Class not found", http.StatusBadRequest)
		return
	}

	if booked >= maxPeople {
		http.Error(w, "课程已满", http.StatusBadRequest)
		return
	}

	result, err := tx.Exec("INSERT INTO bookings (member_id, class_id, status) VALUES (?, ?, 'booked')",
		b.MemberID, b.ClassID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if memberType == "按次" {
		res, err := tx.Exec("UPDATE members SET balance = balance - 1 WHERE id=? AND balance >= 1", b.MemberID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			http.Error(w, "课时余额不足", http.StatusBadRequest)
			return
		}
	}

	tx.Commit()

	id, _ := result.LastInsertId()
	b.ID = int(id)
	b.Status = "booked"
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(b)
}

func getBookings(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT b.id, b.member_id, m.nickname, b.class_id, c.name, b.status, b.create_time
		FROM bookings b
		JOIN members m ON b.member_id = m.id
		JOIN classes c ON b.class_id = c.id
		ORDER BY b.create_time DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	bookings := []Booking{}
	for rows.Next() {
		var b Booking
		var ct string
		rows.Scan(&b.ID, &b.MemberID, &b.MemberName, &b.ClassID, &b.ClassName, &b.Status, &ct)
		b.CreateTime, _ = time.Parse(time.RFC3339, ct)
		bookings = append(bookings, b)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookings)
}

func cancelBooking(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/bookings/cancel/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var req struct {
		MemberID int `json:"member_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var memberID int
	var status string
	err = tx.QueryRow("SELECT member_id, status FROM bookings WHERE id=?", id).Scan(&memberID, &status)
	if err != nil {
		http.Error(w, "Booking not found", http.StatusBadRequest)
		return
	}

	if memberID != req.MemberID {
		http.Error(w, "无权取消此预约", http.StatusForbidden)
		return
	}

	if status != "booked" {
		http.Error(w, "Only booked bookings can be cancelled", http.StatusBadRequest)
		return
	}

	var memberType string
	err = tx.QueryRow("SELECT member_type FROM members WHERE id=?", memberID).Scan(&memberType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = tx.Exec("UPDATE bookings SET status='cancelled' WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if memberType == "按次" {
		_, err = tx.Exec("UPDATE members SET balance = balance + 1 WHERE id=?", memberID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	tx.Commit()
	w.WriteHeader(http.StatusOK)
}

func checkinBooking(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/bookings/checkin/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE bookings SET status='checked_in' WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func main() {
	port := flag.String("port", "5300", "port to listen on")
	flag.Parse()

	if err := initDB(); err != nil {
		fmt.Println("Failed to init database:", err)
		os.Exit(1)
	}
	defer db.Close()

	dir, _ := os.Getwd()
	staticDir := filepath.Join(dir, "static")

	http.HandleFunc("/api/members", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			getMembers(w, r)
		case "POST":
			createMember(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/members/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PUT":
			updateMember(w, r)
		case "DELETE":
			deleteMember(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/classes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			getClasses(w, r)
		case "POST":
			createClass(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/classes/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PUT":
			updateClass(w, r)
		case "DELETE":
			deleteClass(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/bookings", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			getBookings(w, r)
		case "POST":
			createBooking(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/bookings/cancel/", cancelBooking)
	http.HandleFunc("/api/bookings/checkin/", checkinBooking)

	fs := http.FileServer(http.Dir(staticDir))
	http.Handle("/", fs)

	fmt.Printf("Server starting on port %s...\n", *port)
	fmt.Printf("Visit http://localhost:%s\n", *port)
	http.ListenAndServe(":"+*port, nil)
}

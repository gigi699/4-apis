package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	_ "modernc.org/sqlite"
)

var db *sql.DB

type Order struct {
	ID        int64   `json:"id"`
	UserID    int64   `json:"user_id"`
	ProductID int64   `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Total     float64 `json:"total"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

// Respuestas JSON
func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{
		"message": message,
	})
}

// Inicializar SQLite
func initDB() {
	path := os.Getenv("DB_PATH")

	if path == "" {
		path = "/data/orders.db"
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		log.Fatal(err)
	}

	var err error

	db, err = sql.Open("sqlite", path)

	if err != nil {
		log.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL CHECK(quantity > 0),
			total REAL NOT NULL CHECK(total >= 0),
			status TEXT NOT NULL DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)

	if err != nil {
		log.Fatal(err)
	}
}

// Estado del servicio
func health(w http.ResponseWriter, r *http.Request) {
	if err := db.Ping(); err != nil {
		fail(w, 503, "Database unavailable")
		return
	}

	respond(w, 200, map[string]string{
		"service": "orders-api",
		"status":  "healthy",
	})
}

// Crear pedido
func createOrder(w http.ResponseWriter, r *http.Request) {
	var order Order

	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		fail(w, 400, "Invalid JSON")
		return
	}

	if order.UserID <= 0 ||
		order.ProductID <= 0 ||
		order.Quantity <= 0 ||
		order.Total < 0 {

		fail(w, 400, "Invalid order information")
		return
	}

	order.Status = "pending"

	result, err := db.Exec(`
		INSERT INTO orders
		(user_id, product_id, quantity, total, status)
		VALUES (?, ?, ?, ?, ?)
	`, order.UserID, order.ProductID,
		order.Quantity, order.Total, order.Status)

	if err != nil {
		fail(w, 500, "Could not create order")
		return
	}

	order.ID, err = result.LastInsertId()

	if err != nil {
		fail(w, 500, "Could not retrieve order ID")
		return
	}

	err = db.QueryRow(
		"SELECT created_at FROM orders WHERE id = ?",
		order.ID,
	).Scan(&order.CreatedAt)

	if err != nil {
		fail(w, 500, "Could not retrieve order")
		return
	}

	respond(w, 201, order)
}

// Consultar todos los pedidos
func getOrders(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT id, user_id, product_id,
		quantity, total, status, created_at
		FROM orders ORDER BY id
	`)

	if err != nil {
		fail(w, 500, "Could not retrieve orders")
		return
	}

	defer rows.Close()

	orders := []Order{}

	for rows.Next() {
		var order Order

		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.ProductID,
			&order.Quantity,
			&order.Total,
			&order.Status,
			&order.CreatedAt,
		)

		if err != nil {
			fail(w, 500, "Database error")
			return
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		fail(w, 500, "Database error")
		return
	}

	respond(w, 200, orders)
}

// Consultar pedido por ID
func getOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		fail(w, 400, "Invalid ID")
		return
	}

	var order Order

	err = db.QueryRow(`
		SELECT id, user_id, product_id,
		quantity, total, status, created_at
		FROM orders WHERE id = ?
	`, id).Scan(
		&order.ID,
		&order.UserID,
		&order.ProductID,
		&order.Quantity,
		&order.Total,
		&order.Status,
		&order.CreatedAt,
	)

	if err == sql.ErrNoRows {
		fail(w, 404, "Order not found")
		return
	}

	if err != nil {
		fail(w, 500, "Database error")
		return
	}

	respond(w, 200, order)
}

// Actualizar estado del pedido
func updateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		fail(w, 400, "Invalid ID")
		return
	}

	var body struct {
		Status string `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, 400, "Invalid JSON")
		return
	}

	switch body.Status {
	case "pending", "processing", "completed", "cancelled":
	default:
		fail(w, 400, "Invalid order status")
		return
	}

	result, err := db.Exec(
		"UPDATE orders SET status = ? WHERE id = ?",
		body.Status, id,
	)

	if err != nil {
		fail(w, 500, "Could not update order")
		return
	}

	affected, err := result.RowsAffected()

	if err != nil {
		fail(w, 500, "Database error")
		return
	}

	if affected == 0 {
		fail(w, 404, "Order not found")
		return
	}

	respond(w, 200, map[string]any{
		"id":      id,
		"status":  body.Status,
		"message": "Order updated successfully",
	})
}

// Eliminar pedido
func deleteOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		fail(w, 400, "Invalid ID")
		return
	}

	result, err := db.Exec(
		"DELETE FROM orders WHERE id = ?", id,
	)

	if err != nil {
		fail(w, 500, "Could not delete order")
		return
	}

	affected, err := result.RowsAffected()

	if err != nil {
		fail(w, 500, "Database error")
		return
	}

	if affected == 0 {
		fail(w, 404, "Order not found")
		return
	}

	respond(w, 200, map[string]string{
		"message": "Order deleted successfully",
	})
}

func main() {
	initDB()
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("POST /orders", createOrder)
	mux.HandleFunc("GET /orders", getOrders)
	mux.HandleFunc("GET /orders/{id}", getOrder)
	mux.HandleFunc("PUT /orders/{id}", updateOrder)
	mux.HandleFunc("DELETE /orders/{id}", deleteOrder)

	log.Println("Orders API running on port 8002")

	log.Fatal(http.ListenAndServe(":8002", mux))
}
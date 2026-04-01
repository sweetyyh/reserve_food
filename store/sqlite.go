package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

type MenuItem struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Name        string `json:"name"`
	Price       int    `json:"price"`
	Tag         string `json:"tag"`
	Featured    bool   `json:"featured"`
	Rating      string `json:"rating"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
}

type OrderItem struct {
	ID       string
	Name     string
	Quantity int
}

type Order struct {
	OrderNumber string
	OrderType   string
	ContactInfo string
	OrderNote   string
	Items       []OrderItem
}

func Init() error {
	if db != nil {
		return nil
	}

	if err := os.MkdirAll("data", 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	conn, err := sql.Open("sqlite", filepath.ToSlash(filepath.Join("data", "yierbubu.db")))
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}

	conn.SetMaxOpenConns(1)

	if err := conn.Ping(); err != nil {
		conn.Close()
		return fmt.Errorf("ping sqlite: %w", err)
	}

	if err := createSchema(conn); err != nil {
		conn.Close()
		return err
	}

	if err := syncMenu(conn); err != nil {
		conn.Close()
		return err
	}

	db = conn
	return nil
}

func createSchema(conn *sql.DB) error {
	schema := []string{
		`CREATE TABLE IF NOT EXISTS menus (
			id TEXT PRIMARY KEY,
			category TEXT NOT NULL,
			name TEXT NOT NULL,
			price INTEGER NOT NULL,
			tag TEXT NOT NULL,
			featured INTEGER NOT NULL,
			rating TEXT NOT NULL,
			icon TEXT NOT NULL,
			description TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_number TEXT NOT NULL UNIQUE,
			order_type TEXT NOT NULL,
			contact_info TEXT NOT NULL,
			order_note TEXT NOT NULL,
			item_count INTEGER NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			menu_item_id TEXT NOT NULL,
			name TEXT NOT NULL,
			quantity INTEGER NOT NULL,
			FOREIGN KEY(order_id) REFERENCES orders(id)
		);`,
	}

	for _, stmt := range schema {
		if _, err := conn.Exec(stmt); err != nil {
			return fmt.Errorf("create schema: %w", err)
		}
	}

	return nil
}

func syncMenu(conn *sql.DB) error {
	payload, err := readSeedMenuFile()
	if err != nil {
		return err
	}

	var source struct {
		Menu []MenuItem `json:"menu"`
	}
	if err := json.Unmarshal(payload, &source); err != nil {
		return fmt.Errorf("parse sync menu: %w", err)
	}

	tx, err := conn.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("begin menu sync tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO menus (id, category, name, price, tag, featured, rating, icon, description)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			category = excluded.category,
			name = excluded.name,
			price = excluded.price,
			tag = excluded.tag,
			featured = excluded.featured,
			rating = excluded.rating,
			icon = excluded.icon,
			description = excluded.description
	`)
	if err != nil {
		return fmt.Errorf("prepare menu sync: %w", err)
	}
	defer stmt.Close()

	ids := make([]string, 0, len(source.Menu))
	for _, item := range source.Menu {
		ids = append(ids, item.ID)
		if _, err := stmt.Exec(
			item.ID,
			item.Category,
			item.Name,
			item.Price,
			item.Tag,
			boolToInt(item.Featured),
			item.Rating,
			item.Icon,
			item.Description,
		); err != nil {
			return fmt.Errorf("upsert sync menu: %w", err)
		}
	}

	if len(ids) == 0 {
		if _, err := tx.Exec(`DELETE FROM menus`); err != nil {
			return fmt.Errorf("clear menus: %w", err)
		}
	} else {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
		args := make([]any, 0, len(ids))
		for _, id := range ids {
			args = append(args, id)
		}
		if _, err := tx.Exec(
			fmt.Sprintf(`DELETE FROM menus WHERE id NOT IN (%s)`, placeholders),
			args...,
		); err != nil {
			return fmt.Errorf("delete stale menus: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit menu sync: %w", err)
	}

	return nil
}

func readSeedMenuFile() ([]byte, error) {
	candidates := []string{
		filepath.Join("frontend", "public", "data", "menu.json"),
		filepath.Join("src", "data", "menu.json"),
	}

	for _, path := range candidates {
		payload, err := os.ReadFile(path)
		if err == nil {
			return payload, nil
		}
	}

	return nil, errors.New("seed menu file not found")
}

func ListMenuItems(ctx context.Context) ([]MenuItem, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, category, name, price, tag, featured, rating, icon, description
		FROM menus
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("query menus: %w", err)
	}
	defer rows.Close()

	var items []MenuItem
	for rows.Next() {
		var item MenuItem
		var featured int
		if err := rows.Scan(
			&item.ID,
			&item.Category,
			&item.Name,
			&item.Price,
			&item.Tag,
			&featured,
			&item.Rating,
			&item.Icon,
			&item.Description,
		); err != nil {
			return nil, fmt.Errorf("scan menu: %w", err)
		}
		item.Featured = featured == 1
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate menus: %w", err)
	}

	return items, nil
}

func CreateOrder(ctx context.Context, order Order) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin order tx: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		INSERT INTO orders (order_number, order_type, contact_info, order_note, item_count, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		order.OrderNumber,
		order.OrderType,
		order.ContactInfo,
		order.OrderNote,
		len(order.Items),
		time.Now().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get order id: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO order_items (order_id, menu_item_id, name, quantity)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("prepare order item insert: %w", err)
	}
	defer stmt.Close()

	for _, item := range order.Items {
		if _, err := stmt.ExecContext(ctx, orderID, item.ID, item.Name, item.Quantity); err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit order: %w", err)
	}

	return nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func NormalizePickupName(name string) string {
	return strings.TrimSpace(name)
}

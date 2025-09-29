package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

// Connection represents a database connection with its status
type Connection struct {
	DB        *sql.DB
	Connected bool
	Error     string
}

// NewConnection creates a new database connection
func NewConnection(dsn string) *Connection {
	if dsn == "" {
		return &Connection{
			Connected: false,
			Error:     "DSN not configured",
		}
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Printf("Database connection failed: %v", err)
		return &Connection{
			Connected: false,
			Error:     err.Error(),
		}
	}

	if err := db.Ping(); err != nil {
		log.Printf("Database ping failed: %v", err)
		db.Close()
		return &Connection{
			Connected: false,
			Error:     err.Error(),
		}
	}

	return &Connection{
		DB:        db,
		Connected: true,
	}
}

// Close closes the database connection
func (c *Connection) Close() {
	if c.DB != nil {
		c.DB.Close()
	}
}

// IsConnected returns true if the connection is established and healthy
func (c *Connection) IsConnected() bool {
	return c.Connected && c.DB != nil
}

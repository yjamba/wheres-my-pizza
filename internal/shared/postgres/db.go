package postgres

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type DB struct {
	connectionString string
	conn             *sql.DB
}

func NewDB(connectionString string) *DB {
	return &DB{
		connectionString: connectionString,
	}
}

func (db *DB) Connect() error {
	conn, err := sql.Open("pgx", db.connectionString)
	if err != nil {
		return err
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return err
	}

	db.conn = conn
	return nil
}

func (db *DB) Close() error {
	if db.conn != nil {
		return db.conn.Close()
	}
	return nil
}

func (db *DB) GetConn() *sql.DB {
	return db.conn
}

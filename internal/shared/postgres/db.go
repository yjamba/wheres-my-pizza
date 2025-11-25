package postgres

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type DB struct {
	config *DBConfig
	conn   *sql.DB
}

func NewDB(config *DBConfig) *DB {
	return &DB{
		config: config,
	}
}

func (db *DB) Connect() error {
	conn, err := sql.Open("pgx", db.config.GetConnectionString())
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

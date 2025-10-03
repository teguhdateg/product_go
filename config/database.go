package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDb() {
	// Ganti sesuai konfigurasi PostgreSQL kamu
	host := "localhost"
	port := 5432
	user := "postgres"
	password := "root"
	dbname := "my_app_db"

	// Format DSN
	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	var err error
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("Gagal membuka koneksi:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Tidak bisa konek ke database:", err)
	}

	fmt.Println("✅ Database berhasil terkoneksi")
}

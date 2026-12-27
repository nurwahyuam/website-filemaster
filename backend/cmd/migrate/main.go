// Perintah: go run ./cmd/migrate up|down
package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/filemaster/backend/internal/config"
	"github.com/filemaster/backend/internal/database"
	"github.com/filemaster/backend/migrations"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		log.Fatal("pakai: migrate up|down (down menghapus tabel beserta datanya)")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("mysql", cfg.DB.DSN(true))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := database.Migrate(context.Background(), db, migrations.FS, os.Args[1] == "up"); err != nil {
		log.Fatal(err)
	}
	log.Println("migrasi", os.Args[1], "selesai")
}

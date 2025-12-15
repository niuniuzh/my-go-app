package main

import (
	"fmt"
	"log"

	"github.com/astaxie/beedb"
	"github.com/niuniuzh/go-demo/internal/model"
	"github.com/niuniuzh/go-demo/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {

	beedb.OnDebug = true
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to open sqlite: %v", err)
	}

	if err := db.AutoMigrate(&model.URL{}); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	repo := repository.New(db)

	long := "https://example.com/some/very/long/path?with=params"
	key, err := repo.CreateShortURL(long)
	if err != nil {
		log.Fatalf("create short url failed: %v", err)
	}

	fmt.Printf("Generated short key: %s\n", key)

	u, err := repo.GetByShortKey(key)
	if err != nil {
		log.Fatalf("get by short key failed: %v", err)
	}

	fmt.Printf("Fetched record: ID=%d, LongURL=%s, ShortKey=%s, Clicks=%d\n", u.ID, u.LongURL, u.ShortKey, u.Clicks)
}

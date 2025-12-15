package repository

import (
	"fmt"

	"github.com/niuniuzh/go-demo/internal/model"
	"github.com/niuniuzh/go-demo/pkg/base62"
	"gorm.io/gorm"
)

// Repo provides methods to persist and retrieve URL records.
type Repo struct {
	db *gorm.DB
}

// New creates a new repository with the given GORM DB.
func New(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

// CreateShortURL inserts a new long URL, generates a Base62 short key from
// the auto-increment ID, updates the record, and returns the short key.
func (r *Repo) CreateShortURL(longURL string) (string, error) {
	if r == nil || r.db == nil {
		return "", fmt.Errorf("repository not initialized")
	}

	u := &model.URL{LongURL: longURL}

	tx := r.db.Begin()
	if err := tx.Create(u).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	key := base62.Encode(u.ID)
	u.ShortKey = key

	if err := tx.Model(u).Update("short_key", key).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	if err := tx.Commit().Error; err != nil {
		return "", err
	}

	return key, nil
}

// GetByShortKey finds a URL record by its short key.
func (r *Repo) GetByShortKey(key string) (*model.URL, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repository not initialized")
	}

	var u model.URL
	if err := r.db.Where("short_key = ?", key).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

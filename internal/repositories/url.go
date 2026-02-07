package repositories

import (
	"context"
	"fmt"
	"url-shortener/internal/storage/pg"
)

type URLRepository struct {
	DB *pg.DB
}

func NewURLRepository(db *pg.DB) (*URLRepository, error) {
	return &URLRepository{DB: db}, nil
}

func (u *URLRepository) SaveUrl(ctx context.Context, url string, alias string) error {
	tx, err := u.DB.Pool.Begin(ctx)
	if err != nil {
		fmt.Errorf("error starting transaction: %v", err)
	}
	defer tx.Rollback(ctx)
	query := "INSERT INTO url (url, alias) VALUES ($1, $2)"
	_, err = tx.Exec(ctx, query, url, alias)
	if err != nil {
		return fmt.Errorf("error inserting url: %v", err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

func (u *URLRepository) GetUrl(ctx context.Context, alias string) (string, error) {
	var url string
	query := "SELECT url FROM url WHERE alias = $1"
	err := u.DB.Pool.QueryRow(ctx, query, alias).Scan(&url)
	if err != nil {
		return "", fmt.Errorf("error getting url: %v", err)
	}
	return url, nil
}

func (u *URLRepository) DeleteUrl(ctx context.Context, alias string) error {
	tx, err := u.DB.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("error starting transaction: %v", err)
	}
	defer tx.Rollback(ctx)
	query := "DELETE FROM url WHERE alias = $1"
	_, err = tx.Exec(ctx, query, alias)
	if err != nil {
		return fmt.Errorf("error deleting url: %v", err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

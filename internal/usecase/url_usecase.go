package usecase

import (
	"context"
	"url-shortener/pkg/hash"
)

type URLRepository interface {
	SaveUrl(ctx context.Context, url string, alias string) error
	GetUrl(ctx context.Context, alias string) (string, error)
}
type URLUseCase struct {
	repo URLRepository
}

func NewURLUseCase(repo URLRepository) *URLUseCase {
	return &URLUseCase{repo: repo}
}

func (uc *URLUseCase) ShortenURL(ctx context.Context, url string) (string, error) {
	alias := hash.GenerateShortHash(url)
	err := uc.repo.SaveUrl(ctx, url, alias)
	if err != nil {
		return "", err
	}
	return alias, nil
}

func (uc *URLUseCase) GetOriginalURL(ctx context.Context, alias string) (string, error) {
	url, err := uc.repo.GetUrl(ctx, alias)

	if err != nil {
		return "", err
	}
	return url, nil
}

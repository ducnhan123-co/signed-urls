package news

import (
	"context"
	"fmt"
	"time"

	"go-crawl/internal/config"
	"go-crawl/internal/model"
	"go-crawl/internal/signer"

	"github.com/redis/go-redis/v9"
)

type Service struct {
	repo       *Repository
	cfg        *config.ImageConfig
	signer     *signer.Signer
	cache      *redis.Client
	cacheKeyTTL time.Duration
}

func NewService(repo *Repository, cfg *config.ImageConfig, s *signer.Signer, cache *redis.Client) *Service {
	return &Service{
		repo:       repo,
		cfg:        cfg,
		signer:     s,
		cache:      cache,
		cacheKeyTTL: 5 * time.Minute,
	}
}

type CreateNewsRequest struct {
	Title        string `json:"title" binding:"required,max=500"`
	SourceURL    string `json:"source_url" binding:"required,url,max=1000"`
	ThumbnailURL string `json:"thumbnail_url" binding:"required,url,max=1000"`
}

type NewsItem struct {
	ID          uint64 `json:"id"`
	Title       string `json:"title"`
	SourceURL   string `json:"source_url"`
	ThumbnailURL string `json:"thumbnail_url"`
	ImageStatus string `json:"image_status,omitempty"`
}

type ListResponse struct {
	Items []NewsItem `json:"items"`
	Total int64      `json:"total"`
}

func (svc *Service) Create(ctx context.Context, req *CreateNewsRequest) (*model.News, error) {
	news := &model.News{
		Title:        req.Title,
		SourceURL:    req.SourceURL,
		ThumbnailURL: req.ThumbnailURL,
		ImageStatus:  model.ImageStatusPending,
	}
	if err := svc.repo.Create(ctx, news); err != nil {
		return nil, fmt.Errorf("failed to create news: %w", err)
	}
	return news, nil
}

func (svc *Service) List(ctx context.Context) (*ListResponse, error) {
	items, err := svc.repo.List(ctx, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to list news: %w", err)
	}

	total, err := svc.repo.Count(ctx)
	if err != nil {
		total = int64(len(items))
	}

	result := make([]NewsItem, 0, len(items))
	for _, n := range items {
		thumbnailURL, err := svc.resolveThumbnailURL(ctx, &n)
		if err != nil {
			thumbnailURL = svc.defaultThumbnailURL()
		}
		result = append(result, NewsItem{
			ID:           n.ID,
			Title:        n.Title,
			SourceURL:    n.SourceURL,
			ThumbnailURL: thumbnailURL,
		})
	}

	return &ListResponse{Items: result, Total: total}, nil
}

func (svc *Service) resolveThumbnailURL(ctx context.Context, n *model.News) (string, error) {
	if n.ImageStatus != model.ImageStatusUploaded || n.InternalImagePath == "" {
		return svc.defaultThumbnailURL(), nil
	}

	cacheKey := fmt.Sprintf("signed_url:%s", n.InternalImagePath)
	if svc.cache != nil {
		cached, err := svc.cache.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			return cached, nil
		}
	}

	url, _ := svc.signer.GenerateSignedURL(n.InternalImagePath)

	if svc.cache != nil {
		svc.cache.Set(ctx, cacheKey, url, svc.cacheKeyTTL)
	}

	return url, nil
}

func (svc *Service) defaultThumbnailURL() string {
	return "/cdn/" + svc.cfg.DefaultImage
}

func (svc *Service) GetByID(ctx context.Context, id uint64) (*model.News, error) {
	return svc.repo.GetByID(ctx, id)
}

func (svc *Service) RefreshImage(ctx context.Context, id uint64) error {
	if err := svc.repo.ResetImage(ctx, id); err != nil {
		return fmt.Errorf("failed to reset image: %w", err)
	}
	return nil
}

func (svc *Service) InvalidateCache(ctx context.Context, internalPath string) {
	if svc.cache == nil {
		return
	}
	svc.cache.Del(ctx, fmt.Sprintf("signed_url:%s", internalPath))
}

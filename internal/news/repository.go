package news

import (
	"context"

	"go-crawl/internal/model"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, news *model.News) error {
	return r.db.WithContext(ctx).Create(news).Error
}

func (r *Repository) GetByID(ctx context.Context, id uint64) (*model.News, error) {
	var news model.News
	err := r.db.WithContext(ctx).First(&news, id).Error
	if err != nil {
		return nil, err
	}
	return &news, nil
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]model.News, error) {
	var items []model.News
	query := r.db.WithContext(ctx).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}
	err := query.Find(&items).Error
	return items, err
}

func (r *Repository) UpdateImageStatus(ctx context.Context, id uint64, status model.ImageStatus, internalPath string) error {
	updates := map[string]interface{}{
		"image_status":       status,
		"internal_image_path": internalPath,
	}
	return r.db.WithContext(ctx).Model(&model.News{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) ResetImage(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Model(&model.News{}).Where("id = ?", id).Updates(map[string]interface{}{
		"image_status":        model.ImageStatusPending,
		"internal_image_path": "",
	}).Error
}

func (r *Repository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.News{}).Count(&count).Error
	return count, err
}

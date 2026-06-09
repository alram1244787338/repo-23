package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type ConfigRepository struct {
	db *gorm.DB
}

func NewConfigRepository(db *gorm.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

func (r *ConfigRepository) GetAll() ([]models.Config, error) {
	var configs []models.Config
	err := r.db.Find(&configs).Error
	return configs, err
}

func (r *ConfigRepository) GetByKey(key string) (*models.Config, error) {
	var cfg models.Config
	err := r.db.Where("key = ?", key).First(&cfg).Error
	return &cfg, err
}

func (r *ConfigRepository) Upsert(cfg *models.Config) error {
	return r.db.Save(cfg).Error
}

func (r *ConfigRepository) Delete(key string) error {
	return r.db.Where("key = ?", key).Delete(&models.Config{}).Error
}
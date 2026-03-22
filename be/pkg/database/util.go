package database

import (
	"dana_map/pkg/dto"

	"gorm.io/gorm"
)

func Paginate(p *dto.Pagination) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(p.Offset).Limit(p.Limit)
	}
}

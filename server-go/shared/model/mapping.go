package model

import (
	"time"

	"gorm.io/plugin/optimisticlock"
)

type Mapping struct {
	MappingId int `gorm:"primaryKey"`
	Version   optimisticlock.Version
	AnimeId   int
	Anime     *Anime `gorm:"foreignKey:AnimeId"`

	SourcePlatform Platform
	PlatformId     string

	RawScore             *float64
	NormalizedScore      *float64
	RawPopularity        *float64
	NormalizedPopularity *float64

	UpdatedAt time.Time `gorm:"column:update_time"`

	MappingInfo MappingInfo `gorm:"embedded"`
}

package model

import "time"

type MappingInfo struct {
	Title      AnimeTitles `gorm:"embedded"`
	CoverImage *string
	StartDate  *time.Time
}

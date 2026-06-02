package model

import (
	"shared/dto"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/plugin/optimisticlock"
)

type Anime struct {
	AnimeId      int `gorm:"primaryKey"`
	Version      optimisticlock.Version
	Title        AnimeTitles `gorm:"embedded"`
	CoverImage   *string
	StartDate    *time.Time
	AverageScore *float64
	Popularity   *float64
	ReviewStatus ReviewStatus
	Mappings     []Mapping `gorm:"foreignKey:AnimeId"`
}

func ReviewStatusIsAPPROVED() func(*gorm.Statement) {
	return ReviewStatusIs(ReviewStatusAPPROVED)
}

func ReviewStatusIs(status ReviewStatus) func(*gorm.Statement) {
	return func(conn *gorm.Statement) {
		conn.Where("review_status = ?", status)
	}
}

func OrderBy(sortBy dto.SortBy) func(*gorm.Statement) {
	return func(conn *gorm.Statement) {
		switch sortBy {
		case dto.SortBySCORE:
			conn.Order("average_score desc")
		case dto.SortByPOPULARITY:
			conn.Order("popularity desc")
		}
	}
}

func IdEqual(animeId int) func(*gorm.Statement) {
	return func(conn *gorm.Statement) {
		conn.Where("anime_id = ?", animeId)
	}
}

func StartDateBetween(timeRange *dto.TimeRange) func(*gorm.Statement) {
	return func(conn *gorm.Statement) {
		if timeRange == nil {
			return
		}
		conn.Where("start_date >= ?", timeRange.Start).
			Where("start_date <= ?", timeRange.End)
	}
}

func SimilarTitle(keyword string) func(*gorm.Statement) {
	return func(conn *gorm.Statement) {
		threshold := 0.3
		likePattern := "%" + keyword + "%"

		conn.
			Where(
				`(
				word_similarity(?, title_native) > ? OR title_native ILIKE ? OR
            	word_similarity(?, title_romaji) > ? OR title_romaji ILIKE ? OR
          		word_similarity(?, title_en)     > ? OR title_en     ILIKE ? OR
          		word_similarity(?, title_cn)     > ? OR title_cn     ILIKE ?)`,
				keyword, threshold, likePattern,
				keyword, threshold, likePattern,
				keyword, threshold, likePattern,
				keyword, threshold, likePattern,
			).
			Order(clause.OrderBy{
				Expression: clause.Expr{
					SQL:  "greatest(word_similarity(?, title_native), word_similarity(?, title_romaji), word_similarity(?, title_en), word_similarity(?, title_cn)) DESC",
					Vars: []interface{}{keyword, keyword, keyword, keyword},
				},
			})
	}
}

package service

import (
	"context"
	"shared/common"
	"shared/db"
	"shared/dto"
	"shared/model"
	"shared/service"

	"gorm.io/gorm"
)

func GetAnimeById(animeId int) (model.Anime, error) {
	ctx := context.Background()

	conn := gorm.G[model.Anime](db.GetDb()).
		Preload("Mappings", nil).
		Scopes(
			model.ReviewStatusIsAPPROVED(),
			model.IdEqual(animeId),
		)

	return conn.First(ctx)
}

func GetAnimePage(
	year *int,
	season *dto.Season,
	pageNumber, pageSize int,
	sortBy dto.SortBy,
) (*common.Page[model.Anime], error) {
	conn := gorm.G[model.Anime](db.GetDb()).
		Preload("Mappings", nil).
		Scopes(
			model.ReviewStatusIsAPPROVED(),
			model.OrderBy(sortBy),
			model.StartDateBetween(service.GetStartDateRange(year, season)),
		)
	return common.Paginate[model.Anime](conn, pageNumber, pageSize)
}

func GetAnimePageBySearch(
	keyword string,
	pageNumber, pageSize int,
) (*common.Page[model.Anime], error) {
	conn := gorm.G[model.Anime](db.GetDb()).
		Preload("Mappings", nil).
		Scopes(
			model.ReviewStatusIsAPPROVED(),
			model.SimilarTitle(keyword),
		)
	return common.Paginate[model.Anime](conn, pageNumber, pageSize)
}

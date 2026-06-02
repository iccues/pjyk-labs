package dto

import (
	"shared/model"
	"shared/util"
)

type AnimeDetailDto struct {
	AnimeId      int               `json:"animeId"`
	Title        model.AnimeTitles `json:"title"`
	CoverImage   *string           `json:"coverImage"`
	StartDate    *string           `json:"startDate"`
	AverageScore *float64          `json:"averageScore"`
	Popularity   *float64          `json:"popularity"`
	Mappings     []MappingDto      `json:"mappings"`
}

func ToAnimeDetailDto(anime model.Anime) AnimeDetailDto {
	var startDateStr *string
	if anime.StartDate != nil {
		startDateStr = new(anime.StartDate.Format("2006-01-02"))
	}

	return AnimeDetailDto{
		AnimeId:      anime.AnimeId,
		Title:        anime.Title,
		CoverImage:   anime.CoverImage,
		StartDate:    startDateStr,
		AverageScore: anime.AverageScore,
		Popularity:   anime.Popularity,
		Mappings:     util.Map(anime.Mappings, ToMappingDto),
	}
}

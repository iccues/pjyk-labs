package dto

import (
	"shared/model"
)

type AnimeDto struct {
	AnimeId      int               `json:"animeId"`
	Title        model.AnimeTitles `json:"title"`
	CoverImage   *string           `json:"coverImage"`
	StartDate    *string           `json:"startDate"`
	AverageScore *float64          `json:"averageScore"`
	Popularity   *float64          `json:"popularity"`
}

func ToAnimeDto(anime model.Anime) AnimeDto {
	var startDateStr *string
	if anime.StartDate != nil {
		startDateStr = new(anime.StartDate.Format("2006-01-02"))
	}

	return AnimeDto{
		AnimeId:      anime.AnimeId,
		Title:        anime.Title,
		CoverImage:   anime.CoverImage,
		StartDate:    startDateStr,
		AverageScore: anime.AverageScore,
		Popularity:   anime.Popularity,
	}
}

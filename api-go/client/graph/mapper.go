package graph

import (
	"client/graph/model"
	sharedcommon "shared/common"
	shareddto "shared/dto"
	sharedmodel "shared/model"
)

func valueOrDefault[T any](value *T, fallback T) T {
	if value == nil {
		return fallback
	}
	return *value
}

func toSharedSeason(season *model.Season) *shareddto.Season {
	if season == nil {
		return nil
	}
	return new(shareddto.Season(*season))
}

func toSharedSortBy(sortBy *model.SortBy) shareddto.SortBy {
	if sortBy == nil {
		return shareddto.SortBySCORE
	}
	return shareddto.SortBy(*sortBy)
}

func toGraphAnimePage(page *sharedcommon.Page[sharedmodel.Anime]) *model.AnimePage {
	if page == nil {
		return nil
	}

	content := make([]*model.Anime, 0, len(page.Content))
	for _, anime := range page.Content {
		content = append(content, toGraphAnime(anime))
	}

	return &model.AnimePage{
		Content: content,
		PageInfo: &model.PageInfo{
			Size:          page.PageInfo.Size,
			Number:        page.PageInfo.Number,
			TotalElements: int(page.PageInfo.TotalElements),
			TotalPages:    int(page.PageInfo.TotalPages),
		},
	}
}

func toGraphAnime(anime sharedmodel.Anime) *model.Anime {
	var startDate *string
	if anime.StartDate != nil {
		startDate = new(anime.StartDate.Format("2006-01-02"))
	}

	return &model.Anime{
		AnimeID:      anime.AnimeId,
		Title:        toGraphAnimeTitles(anime.Title),
		CoverImage:   anime.CoverImage,
		StartDate:    startDate,
		AverageScore: anime.AverageScore,
		Popularity:   anime.Popularity,
		Mappings:     toGraphMappings(anime.Mappings),
	}
}

func toGraphAnimeTitles(titles sharedmodel.AnimeTitles) *model.AnimeTitles {
	return &model.AnimeTitles{
		TitleNative: titles.TitleNative,
		TitleRomaji: titles.TitleRomaji,
		TitleEn:     titles.TitleEn,
		TitleCn:     titles.TitleCn,
	}
}

func toGraphMappings(mappings []sharedmodel.Mapping) []*model.Mapping {
	result := make([]*model.Mapping, 0, len(mappings))
	for _, mapping := range mappings {
		result = append(result, &model.Mapping{
			MappingID:            mapping.MappingId,
			SourcePlatform:       model.Platform(mapping.SourcePlatform),
			PlatformID:           mapping.PlatformId,
			RawScore:             mapping.RawScore,
			NormalizedScore:      mapping.NormalizedScore,
			RawPopularity:        mapping.RawPopularity,
			NormalizedPopularity: mapping.NormalizedPopularity,
		})
	}
	return result
}

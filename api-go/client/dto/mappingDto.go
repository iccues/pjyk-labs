package dto

import "shared/model"

type MappingDto struct {
	MappingId int `json:"mappingId"`

	SourcePlatform model.Platform `json:"sourcePlatform"`
	PlatformId     string         `json:"platformId"`

	RawScore             *float64 `json:"rawScore"`
	NormalizedScore      *float64 `json:"normalizedScore"`
	RawPopularity        *float64 `json:"rawPopularity"`
	NormalizedPopularity *float64 `json:"normalizedPopularity"`
}

func ToMappingDto(mapping model.Mapping) MappingDto {
	return MappingDto{
		MappingId:            mapping.MappingId,
		SourcePlatform:       mapping.SourcePlatform,
		PlatformId:           mapping.PlatformId,
		RawScore:             mapping.RawScore,
		NormalizedScore:      mapping.NormalizedScore,
		RawPopularity:        mapping.RawPopularity,
		NormalizedPopularity: mapping.NormalizedPopularity,
	}
}

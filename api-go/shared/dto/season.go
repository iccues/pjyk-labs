package dto

import "time"

type Season string

const (
	SeasonWINTER Season = "WINTER"
	SeasonSPRING Season = "SPRING"
	SeasonSUMMER Season = "SUMMER"
	SeasonFALL   Season = "FALL"
)

func (season *Season) IsValid() bool {
	if season == nil {
		return false
	}
	switch *season {
	case SeasonWINTER, SeasonSPRING, SeasonSUMMER, SeasonFALL:
		return true
	default:
		return false
	}
}

func (season *Season) ToMonth() time.Month {
	switch *season {
	case SeasonWINTER:
		return 1
	case SeasonSPRING:
		return 4
	case SeasonSUMMER:
		return 7
	case SeasonFALL:
		return 10
	}
	return 1
}

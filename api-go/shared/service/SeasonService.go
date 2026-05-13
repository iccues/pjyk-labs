package service

import (
	"shared/dto"
	"time"
)

func GetStartDateRange(year *int, season *dto.Season) *dto.TimeRange {
	if year == nil {
		return nil
	}

	if !season.IsValid() {
		start := time.Date(*year, 1, 1, 0, 0, 0, 0, time.Local).
			AddDate(0, -1, 0)
		end := start.AddDate(1, 0, 0)
		return &dto.TimeRange{
			Start: start,
			End:   end,
		}
	}

	start := time.Date(*year, season.ToMonth(), 1, 0, 0, 0, 0, time.Local).
		AddDate(0, -1, 0)
	end := start.AddDate(0, 3, 0)
	return &dto.TimeRange{
		Start: start,
		End:   end,
	}
}

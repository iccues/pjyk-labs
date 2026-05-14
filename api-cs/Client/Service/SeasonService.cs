using Shared.Dto;

namespace Client.Service;

public static class SeasonService
{
    public static DateOnlyRange? GetStartDateRange(int? year, Season? season)
    {
        DateOnly start;
        DateOnly end;

        if (year == null)
        {
            return null;
        }

        if (season == null)
        {
            start = new DateOnly(year.Value, 1, 1).AddMonths(-1);
            end = start.AddYears(1);
            return new DateOnlyRange(start, end);
        }

        start = new DateOnly(year.Value, season.Value.ToMonth(), 1).AddMonths(-1);
        end = start.AddMonths(3);
        return new DateOnlyRange(start, end);
    }
}

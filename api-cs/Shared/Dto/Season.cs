namespace Shared.Dto;

public enum Season
{
    WINTER,
    SPRING,
    SUMMER,
    FALL,
}

public static class SeasonExtensions
{
    public static int ToMonth(this Season season)
    {
        return season switch
        {
            Season.WINTER => 1,
            Season.SPRING => 4,
            Season.SUMMER => 7,
            Season.FALL => 10,
            _ => throw new ArgumentOutOfRangeException(nameof(season), season, null)
        };
    }
}

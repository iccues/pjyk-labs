using Microsoft.EntityFrameworkCore;
using Shared.Common;
using Shared.Data;
using Shared.Dto;
using Shared.Models;

namespace Client.Service;

public class AnimeService(PjykContext context)
{
    public Task<Page<Anime>> GetAnimePage(
        int? year, Season? season,
        int pageNumber, int pageSize,
        SortBy sortBy
    )
    {
        var startDateRange = SeasonService.GetStartDateRange(year, season);

        return context.Anime
            .WhereIsApproved()
            .StartDateBetween(startDateRange)
            .OrderBy(sortBy)
            .ToPageAsync(pageNumber, pageSize);
    }

    public Task<Page<Anime>> GetAnimePageBySearch(
        string keyword,
        int pageNumber, int pageSize
    )
    {
        return context.Anime
            .WhereIsApproved()
            .SimilarTitles(keyword)
            .ToPageAsync(pageNumber, pageSize);
    }

    public Task<Anime?> GetAnime(int id)
    {
        return context.Anime
            .Include(a => a.Mappings)
            .WhereIsApproved()
            .SingleOrDefaultAsync(a => a.AnimeId == id);
    }
}

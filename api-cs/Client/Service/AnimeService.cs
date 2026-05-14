using Microsoft.EntityFrameworkCore;
using Shared.Common;
using Shared.Data;
using Shared.Dto;
using Shared.Models;

namespace Client.Service;

public class AnimeService(PjykContext context)
{
    public Page<Anime> GetAnimePage(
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
            .ToPage(pageNumber, pageSize);
    }

    public Page<Anime> GetAnimePageBySearch(
        string keyword,
        int pageNumber, int pageSize
    )
    {
        return context.Anime
            .WhereIsApproved()
            .SimilarTitles(keyword)
            .ToPage(pageNumber, pageSize);
    }

    public Anime? GetAnime(int id)
    {
        return context.Anime
            .Include(a => a.Mappings)
            .WhereIsApproved()
            .SingleOrDefault(a => a.AnimeId == id);
    }
}

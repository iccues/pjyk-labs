using System.ComponentModel.DataAnnotations;
using Microsoft.EntityFrameworkCore;
using Shared.Dto;

namespace Shared.Models;

public class Anime
{
    [Key]
    public int AnimeId { get; set; }

    public string? CoverImage { get; set; }
    public AnimeTitles Title { get; set; }
    public DateOnly? StartDate { get; set; }
    public double? AverageScore { get; set; }
    public double? Popularity { get; set; }
    public ReviewStatus ReviewStatus { get; set; }

    public List<Mapping> Mappings { get; set; } = new();
}

public static class AnimeQueryExtensions
{
    public static IQueryable<Anime> WhereReviewStatusIs(this IQueryable<Anime> query, ReviewStatus reviewStatus)
    {
        return query.Where(a => a.ReviewStatus == reviewStatus);
    }

    public static IQueryable<Anime> WhereIsApproved(this IQueryable<Anime> query)
    {
        return query.WhereReviewStatusIs(ReviewStatus.APPROVED);
    }

    public static IQueryable<Anime> OrderBy(this IQueryable<Anime> query, SortBy sortBy)
    {
        return sortBy switch
        {
            SortBy.SCORE => query.OrderByDescending(a => a.AverageScore),
            SortBy.POPULARITY => query.OrderByDescending(a => a.Popularity),
            _ => query
        };
    }

    public static IQueryable<Anime> StartDateBetween(this IQueryable<Anime> query, DateOnlyRange? range)
    {
        return range == null ? query : query.Where(a => a.StartDate >= range.Start && a.StartDate <= range.End);
    }

    public static IQueryable<Anime> SimilarTitles(this IQueryable<Anime> query, string keyword)
    {
        if (string.IsNullOrEmpty(keyword))
        {
            return query.Where(_ => false);
        }

        var like = $"%{keyword}%";
        return query
            .Where(a =>
                EF.Functions.TrigramsWordSimilarity(keyword, a.Title.TitleNative ?? "") > 0.3 ||
                EF.Functions.ILike(a.Title.TitleNative ?? "", like) ||
                EF.Functions.TrigramsWordSimilarity(keyword, a.Title.TitleRomaji ?? "") > 0.3 ||
                EF.Functions.ILike(a.Title.TitleRomaji ?? "", like) ||
                EF.Functions.TrigramsWordSimilarity(keyword, a.Title.TitleEn ?? "") > 0.3 ||
                EF.Functions.ILike(a.Title.TitleEn ?? "", like) ||
                EF.Functions.TrigramsWordSimilarity(keyword, a.Title.TitleCn ?? "") > 0.3 ||
                EF.Functions.ILike(a.Title.TitleCn ?? "", like)
            )
            .OrderByDescending(a => Math.Max(
                Math.Max(
                    EF.Functions.TrigramsWordSimilarity(keyword, a.Title.TitleNative ?? ""),
                    EF.Functions.TrigramsWordSimilarity(keyword, a.Title.TitleRomaji ?? "")
                ),
                Math.Max(
                    EF.Functions.TrigramsWordSimilarity(keyword, a.Title.TitleEn ?? ""),
                    EF.Functions.TrigramsWordSimilarity(keyword, a.Title.TitleCn ?? "")
                )
            ));
    }
}

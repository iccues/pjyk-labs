namespace Shared.Common;

public record Page<T>(
    List<T> Content,
    PageInfo PageInfo
);

public record PageInfo
(
    int Size,
    int Number,
    int TotalElements,
    int TotalPages
);

public static class ContentPageExtensions
{
    public static Page<T> ToPage<T>(this IQueryable<T> content, int pageNumber, int pageSize)
    {
        var total = content.Count();
        var list = content.Skip(pageNumber * pageSize).Take(pageSize);
        
        var pageInfo = new PageInfo(pageSize, pageNumber, total, (total + pageSize - 1) / pageSize);

        return new Page<T>(list.ToList(), pageInfo);
    }
}

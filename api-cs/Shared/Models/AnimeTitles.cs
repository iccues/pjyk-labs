using System.ComponentModel.DataAnnotations.Schema;
using Microsoft.EntityFrameworkCore;

namespace Shared.Models;

[Owned]
public record AnimeTitles
{
    [Column("title_native")]
    public string? TitleNative { get; init; }
    [Column("title_romaji")]
    public string? TitleRomaji { get; init; }
    [Column("title_en")]
    public string? TitleEn { get; init; }
    [Column("title_cn")]
    public string? TitleCn { get; init; }
}

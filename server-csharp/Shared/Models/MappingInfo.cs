using System.ComponentModel.DataAnnotations.Schema;
using Microsoft.EntityFrameworkCore;

namespace Shared.Models;

[Owned]
public class MappingInfo
{
    public AnimeTitles Title { get; set; }
    [Column("cover_image")]
    public string? CoverImage { get; set; }
    [Column("start_date")]
    public DateOnly? StartDate { get; set; }
}

using Shared.Models;

namespace Client.Dto;

public class AnimeDetailDto
{
    public int AnimeId { get; set; }
    
    public string? CoverImage { get; set; }
    public AnimeTitles Title { get; set; }
    public DateOnly? StartDate { get; set; }
    public double? AverageScore { get; set; }
    public double? Popularity { get; set; }
    
    public List<MappingDto> Mappings { get; set; } = new();
}

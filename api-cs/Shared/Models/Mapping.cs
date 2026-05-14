using System.ComponentModel.DataAnnotations;
using System.Text.Json.Serialization;

namespace Shared.Models;

public class Mapping
{
    [Key]
    public int MappingId { get; set; }
    
    [JsonIgnore]
    public Anime? Anime { get; set; }
    public int? AnimeId { get; set; }
    
    public Platform SourcePlatform { get; set; }
    public string PlatformId { get; set; }
    
    public MappingInfo MappingInfo { get; set; }
    
    public double? RawScore { get; set; }
    public double? NormalizedScore { get; set; }
    public double? RawPopularity { get; set; }
    public double? NormalizedPopularity { get; set; }
}

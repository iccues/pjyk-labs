using Shared.Models;

namespace Client.Dto;

public class MappingDto
{
    public int MappingId { get; set; }
    
    public Platform SourcePlatform { get; set; }
    public string PlatformId { get; set; }
    
    public MappingInfo MappingInfo { get; set; }
    
    public double? RawScore { get; set; }
    public double? NormalizedScore { get; set; }
    public double? RawPopularity { get; set; }
    public double? NormalizedPopularity { get; set; }

}

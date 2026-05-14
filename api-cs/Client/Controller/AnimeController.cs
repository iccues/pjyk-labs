using Client.Dto;
using Client.Service;
using MapsterMapper;
using Microsoft.AspNetCore.Mvc;
using Shared.Common;
using Shared.Dto;

namespace Client.Controller;

[ApiController]
[Route("/api/anime")]
public class AnimeController(AnimeService animeService, IMapper mapper) : ControllerBase
{
    [HttpGet]
    public Response<Page<AnimeDto>> GetAnimePage(
        int? year, Season? season,
        int pageNumber = 0, int pageSize = 10,
        SortBy sortBy = SortBy.SCORE
    )
    {
        var animePage = animeService.GetAnimePage(
            year, season, pageNumber, pageSize, sortBy);
        var animePageDto = mapper.Map<Page<AnimeDto>>(animePage);
        return Response<Page<AnimeDto>>.Ok(animePageDto);
    }

    [HttpGet("search")]
    public Response<Page<AnimeDto>> GetAnimePageBySearch(
        string keyword = "",
        int pageNumber = 0, int pageSize = 10
    )
    {
        var animePage = animeService.GetAnimePageBySearch(keyword, pageNumber, pageSize);
        var animePageDto = mapper.Map<Page<AnimeDto>>(animePage);
        return Response<Page<AnimeDto>>.Ok(animePageDto);
    }

    [HttpGet("{id:int}")]
    public Response<AnimeDetailDto?> GetAnime(int id)
    {
        var anime = animeService.GetAnime(id);
        var animeDto = anime == null ? null : mapper.Map<AnimeDetailDto?>(anime);
        return Response<AnimeDetailDto?>.Ok(animeDto);
    }
}

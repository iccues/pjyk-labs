using Client.Dto;
using Client.Service;
using MapsterMapper;
using Microsoft.AspNetCore.Mvc;
using Shared.Common;
using Shared.Dto;

namespace Client.Controller;

[ApiController]
[Route("/api/v1/anime")]
public class AnimeController(AnimeService animeService, IMapper mapper) : ControllerBase
{
    [HttpGet]
    public async Task<Response<Page<AnimeDto>>> GetAnimePage(
        int? year, Season? season,
        int pageNumber = 0, int pageSize = 10,
        SortBy sortBy = SortBy.SCORE
    )
    {
        var animePage = await animeService.GetAnimePage(
            year, season, pageNumber, pageSize, sortBy);
        var animePageDto = mapper.Map<Page<AnimeDto>>(animePage);
        return Response<Page<AnimeDto>>.Ok(animePageDto);
    }

    [HttpGet("search")]
    public async Task<Response<Page<AnimeDto>>> GetAnimePageBySearch(
        string keyword = "",
        int pageNumber = 0, int pageSize = 10
    )
    {
        var animePage = await animeService.GetAnimePageBySearch(keyword, pageNumber, pageSize);
        var animePageDto = mapper.Map<Page<AnimeDto>>(animePage);
        return Response<Page<AnimeDto>>.Ok(animePageDto);
    }

    [HttpGet("{id:int}")]
    public async Task<Response<AnimeDetailDto?>> GetAnime(int id)
    {
        var anime = await animeService.GetAnime(id);
        var animeDto = anime == null ? null : mapper.Map<AnimeDetailDto?>(anime);
        return Response<AnimeDetailDto?>.Ok(animeDto);
    }
}

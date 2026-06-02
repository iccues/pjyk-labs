package handler

import (
	"client/dto"
	"client/service"
	"shared/common"
	dto2 "shared/dto"
	"shared/util"

	"github.com/gin-gonic/gin"
)

func RegisterAnimeRoutes(r *gin.Engine) {
	anime := r.Group("/api/v1/anime")
	{
		anime.GET("", GetAnimePage)
		anime.GET("/search", GetAnimePageBySearch)
		anime.GET("/:id", GetAnimeById)
	}
}

func GetAnimeById(c *gin.Context) {
	var uri struct {
		AnimeId int `uri:"id"`
	}

	err := c.ShouldBindUri(&uri)
	if err != nil {
		c.JSON(500, common.ResponseError(err))
		return
	}

	anime, err := service.GetAnimeById(uri.AnimeId)
	if err != nil {
		c.JSON(500, common.ResponseError(err))
		return
	}

	c.JSON(
		200,
		common.ResponseOk(dto.ToAnimeDetailDto(anime)),
	)
}

func GetAnimePage(c *gin.Context) {
	var query = struct {
		Year       *int         `form:"year"`
		Season     *dto2.Season `form:"season"`
		PageNumber int          `form:"pageNumber"`
		PageSize   int          `form:"pageSize"`
		SortBy     dto2.SortBy  `form:"sortBy"`
	}{
		PageNumber: 0,
		PageSize:   30,
		SortBy:     dto2.SortBySCORE,
	}
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(500, common.ResponseError(err))
		return
	}

	animePage, err := service.GetAnimePage(
		query.Year,
		query.Season,
		query.PageNumber, query.PageSize,
		query.SortBy)
	if err != nil {
		c.JSON(500, common.ResponseError(err))
		return
	}

	animeDtoPage := common.Page[dto.AnimeDto]{
		Content:  util.Map(animePage.Content, dto.ToAnimeDto),
		PageInfo: animePage.PageInfo,
	}

	c.JSON(200, common.ResponseOk(animeDtoPage))
}

func GetAnimePageBySearch(c *gin.Context) {
	var query = struct {
		Keyword    string `form:"keyword"`
		PageNumber int    `form:"pageNumber"`
		PageSize   int    `form:"pageSize"`
	}{
		PageNumber: 0,
		PageSize:   30,
	}
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(500, common.ResponseError(err))
		return
	}

	animePage, err := service.GetAnimePageBySearch(
		query.Keyword,
		query.PageNumber, query.PageSize)
	if err != nil {
		c.JSON(500, common.ResponseError(err))
		return
	}

	animeDtoPage := common.Page[dto.AnimeDto]{
		Content:  util.Map(animePage.Content, dto.ToAnimeDto),
		PageInfo: animePage.PageInfo,
	}

	c.JSON(200, common.ResponseOk(animeDtoPage))
}

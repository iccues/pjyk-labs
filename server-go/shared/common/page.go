package common

import (
	"context"

	"gorm.io/gorm"
)

type Page[T any] struct {
	Content  []T      `json:"content"`
	PageInfo PageInfo `json:"pageInfo"`
}

type PageInfo struct {
	Size          int   `json:"size"`
	Number        int   `json:"number"`
	TotalElements int64 `json:"totalElements"`
	TotalPages    int64 `json:"totalPages"`
}

func Paginate[T any](conn gorm.ChainInterface[T], pageNumber, pageSize int) (*Page[T], error) {
	ctx := context.Background()

	total, err := conn.Count(ctx, "*")
	if err != nil {
		return nil, err
	}

	list, err := conn.Offset(pageNumber * pageSize).Limit(pageSize).Find(ctx)
	if err != nil {
		return nil, err
	}

	return &Page[T]{
		Content: list,
		PageInfo: PageInfo{
			Size:          pageSize,
			Number:        pageNumber,
			TotalPages:    (total + int64(pageSize) - 1) / int64(pageSize),
			TotalElements: total,
		},
	}, nil
}

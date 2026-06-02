package common

type Response[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

func ResponseOk[T any](data T) Response[T] {
	return Response[T]{
		Success: true,
		Data:    data,
	}
}

func ResponseError(err error) Response[any] {
	return Response[any]{
		Success: false,
		Message: err.Error(),
	}
}

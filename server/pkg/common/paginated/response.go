package paginated

type Response[T any] struct {
	Total int64 `json:"total"`
	Items []T   `json:"items"`
}

func NewResponse[T any](items []T, total int64) *Response[T] {
	return &Response[T]{
		Total: total,
		Items: items,
	}
}

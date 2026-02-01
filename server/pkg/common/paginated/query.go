package paginated

const (
	defaultSize = 20
)

type Query struct {
	size int
	page int
}

func NewQuery(size, page int) *Query {
	return &Query{
		size: size,
		page: page,
	}
}

func (q Query) Size() int {
	if q.size <= 0 {
		return defaultSize
	}

	return q.size
}

func (q Query) Page() int {
	if q.page <= 0 {
		return 1
	}

	return q.page
}

func (q Query) Offset() int {
	return (q.Page() - 1) * q.Size()
}

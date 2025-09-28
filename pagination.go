package gormx

type PageMeta struct {
	Current  int   `json:"current_page"`
	Last     int   `json:"last_page"`
	PageSize int   `json:"per_page"`
	Total    int64 `json:"total"`
}

type PaginationParams struct {
	page, pageSize int
}

func NewPagination(p, z int) PaginationParams {
	return PaginationParams{page: p, pageSize: z}
}

func (p *PaginationParams) Page() int {
	// 默认第一页
	if p == nil || p.page == 0 {
		return 1
	}

	return p.page
}

func (p *PaginationParams) PageSize() int {
	// 默认每页 10 个
	if p == nil || p.pageSize == 0 {
		return 10
	}

	return p.pageSize
}

func (p *PaginationParams) Limit() int {
	return p.PageSize()
}

func (p *PaginationParams) Offset() int {
	return (p.Page() - 1) * p.PageSize()
}

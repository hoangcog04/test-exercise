package dto

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func PaginationFromRequest(c *gin.Context, opts ...func(*Pagination)) *Pagination {
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	p := &Pagination{Page: page, Limit: limit}
	for _, o := range opts {
		o(p)
	}
	p.calcOffset()

	return p
}

func OrderByFromRequest(c *gin.Context, allowedOrderFields map[string]bool) string {
	orderBy := c.Query("ordering")
	field := strings.TrimPrefix(orderBy, "-")

	if !allowedOrderFields[field] {
		return "created_at DESC"
	}

	if strings.HasPrefix(orderBy, "-") {
		return field + " DESC"
	}

	return field + " ASC"
}

func (p *Pagination) calcOffset() {
	p.Offset = (p.Page - 1) * p.Limit
}

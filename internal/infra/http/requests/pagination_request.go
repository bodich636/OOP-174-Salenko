package requests

type PaginationRequest struct {
	Page         uint `query:"page"`
	CountPerPage uint `query:"countPerPage"`
}

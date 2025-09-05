package model

type Status string

type JsonResponse struct {
	RequestId  string `json:"request_id"`
	StatusCode int    `json:"status_code"`
	Message    string `json:"messages"`
	Data       any    `json:"data"`
}

type JsonResponseTotal struct {
	RequestId  string `json:"request_id"`
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Total      int    `json:"total"`
	Data       any    `json:"data"`
}

type JsonResponsError struct {
	RequestId        string `json:"request_id"`
	StatusCode       int    `json:"status_code"`
	ErrorMessage     string `json:"error_message"`
	DeveloperMessage any    `json:"developer_message"`
}

type Pagination struct {
	Limit       int      `query:"limit" json:"limit"`
	Page        int      `query:"page" json:"page"`
	Search      string   `query:"search" json:"search"`
	Order       string   `query:"order" json:"order"`
	OrderFields []string `query:"order_fields" json:"order_fields"`
}

func (p *Pagination) GetOrder() string {
	if p.Order == "" {
		return "DESC"
	}
	return p.Order
}

type GormWhere struct {
	Where string
	Value []interface{}
}

type GormSelectJoin struct {
	Select string
	Join   string
}

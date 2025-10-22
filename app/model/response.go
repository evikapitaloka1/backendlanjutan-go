package model

// MetaInfo menyimpan informasi pagination dan filter
type MetaInfo struct {
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
	Total  int    `json:"total"`
	Pages  int    `json:"pages"`
	SortBy string `json:"sortBy"`
	Order  string `json:"order"`
	Search string `json:"search"`
}

// GenericResponse adalah format respons untuk data dengan meta pagination
type GenericResponse[T any] struct {
	Data []T       `json:"data"`
	Meta MetaInfo  `json:"meta"`
}

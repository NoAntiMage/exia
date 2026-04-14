package types

type Resp struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type ArrayData struct {
	Rows any `json:"rows"`
}

type ArrayResp[T any] struct {
	Items []T `json:"items"`
	Page  int `json:"page"`
	Total int `json:"total"`
}

type OptionResp struct {
	Label string `json:"label"`
	Value any    `json:"value"`
	Id    int    `json:"id"`
}

package types

type CreatePermReq struct {
	PermId       int    `json:"permId"`
	PermName     string `json:"permName"`
	ParentPermId int    `json:"parentPermId"`
	PermKey      string `json:"permKey"`
}

type UpdatePermReq struct {
	PermName     string  `json:"permName"`
	ParentPermId *int    `json:"parentPermId"`
	PermKey      *string `json:"permKey"`
}

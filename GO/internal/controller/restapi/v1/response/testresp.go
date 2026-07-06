package response

type TestResp struct {
	Total string `json:"total" example:"42"`
	Res   bool   `json:"res"`
}

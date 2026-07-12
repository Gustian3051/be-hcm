package dto

type Error struct {
	Message string `json:"message"`
	Detail  string `json:"detail"`
}

type Success struct {
	Message string `json:"message"`
}

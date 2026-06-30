package model

// BaseResponse is the common response envelope.
type BaseResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// DataResponse wraps a response with a typed data field.
type DataResponse[T any] struct {
	BaseResponse
	Data T `json:"data"`
}

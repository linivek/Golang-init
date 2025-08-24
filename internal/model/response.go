package model

// APIResponse 通用API响应结构
type APIResponse struct {
	Code    int         `json:"code" example:"200"`
	Message string      `json:"message" example:"操作成功"`
	Data    interface{} `json:"data,omitempty"`
}

// SuccessResponse 成功响应
func SuccessResponse(message string, data interface{}) APIResponse {
	return APIResponse{
		Code:    200,
		Message: message,
		Data:    data,
	}
}

// ErrorResponseWithCode 错误响应
func ErrorResponseWithCode(code int, message string) APIResponse {
	return APIResponse{
		Code:    code,
		Message: message,
	}
}
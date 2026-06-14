package handlers

import (
	"encoding/json"

	"github.com/valyala/fasthttp"
	"github.com/lhzd863/system-auth/models"
)

// SendError 发送错误响应（导出函数）
func SendError(ctx *fasthttp.RequestCtx, code int, message string) {
	ctx.SetStatusCode(code)
	ctx.SetContentType("application/json")
	response := models.Response{
		Code:    code,
		Message: message,
		Data:    []interface{}{},
	}
	ctx.SetBody(encodeJSON(response))
}

// SendSuccess 发送成功响应（导出函数）
func SendSuccess(ctx *fasthttp.RequestCtx, data interface{}) {
	ctx.SetStatusCode(200)
	ctx.SetContentType("application/json")
	response := models.Response{
		Code:    0,
		Message: "success",
		Data:    data,
	}
	ctx.SetBody(encodeJSON(response))
}

// sendError 包内使用的错误响应（小写）
func sendError(ctx *fasthttp.RequestCtx, code int, message string) {
	SendError(ctx, code, message)
}

// sendSuccess 包内使用的成功响应（小写）
func sendSuccess(ctx *fasthttp.RequestCtx, data interface{}) {
	SendSuccess(ctx, data)
}

// encodeJSON 编码JSON为字节数组
func encodeJSON(v interface{}) []byte {
    
	data, _ := json.Marshal(v)
    
    // 处理 Response 结构中的 data 字段为 null 的情况
    var resp map[string]interface{}
    if err := json.Unmarshal(data, &resp); err == nil {
        if resp["data"] == nil {
            resp["data"] = []interface{}{}
        }
        data, _ = json.Marshal(resp)
    }
    
    return data
}
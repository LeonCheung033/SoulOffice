package httpx

import (
	"errors"
	"sync"

	"github.com/gin-gonic/gin"
)

// ERROR 表示错误状态码
const (
	ERROR   = 500
	SUCCESS = 200
)

var (
	// ERRORMSG 表示默认错误信息
	ERRORMSG = errors.New("fail")
	// SUCCESSMSG 表示默认成功信息
	SUCCESSMSG = "success"
)

var (
	// errorHandler 自定义错误处理函数
	errorHandler func(ctx *gin.Context, err error) (int, error)
	// errorLock 错误处理函数读写锁
	errorLock sync.RWMutex
	// okHandler 自定义成功处理函数
	okHandler func(ctx *gin.Context, data any) any
	// okLock 成功处理函数读写锁
	okLock sync.RWMutex
)

// NULL 空数据占位符
var NULL = map[string]interface{}{}

// SetOkHandler 设置自定义成功处理函数
// handler: 自定义处理函数，用于处理成功响应的数据
func SetOkHandler(handler func(ctx *gin.Context, data any) any) {
	okHandler = handler
}

// SetErrorHandler 设置自定义错误处理函数
// handler: 自定义处理函数，用于处理错误响应，返回状态码和错误信息
func SetErrorHandler(handler func(ctx *gin.Context, err error) (int, error)) {
	errorHandler = handler
}

// Response 统一响应结构体
type Response struct {
	Code int         `json:"code"` // 响应状态码
	Data interface{} `json:"data"` // 响应数据
	Msg  string      `json:"msg"`  // 响应消息
}

// Result 返回统一格式的JSON响应
// ctx: Gin上下文
// code: 响应状态码
// data: 响应数据
// msg: 响应消息
func Result(ctx *gin.Context, code int, data interface{}, msg string) {
	ctx.JSON(200, &Response{
		code,
		data,
		msg,
	})
}

// Ok 返回成功的空数据响应
// ctx: Gin上下文
func Ok(ctx *gin.Context) {
	OkWithData(ctx, NULL)
}

// OkWithData 返回带数据的成功响应
// ctx: Gin上下文
// data: 成功响应的数据
func OkWithData(ctx *gin.Context, data interface{}) {
	// 获取自定义成功处理函数
	okLock.RLock()
	handler := okHandler
	okLock.RUnlock()

	// 如果存在自定义处理函数，则先处理数据
	if handler != nil {
		data = handler(ctx, data)
	}
	Result(ctx, SUCCESS, data, SUCCESSMSG)
}

// Fail 返回默认错误响应
// ctx: Gin上下文
func Fail(ctx *gin.Context) {
	FailWithErr(ctx, ERRORMSG)
}

// FailWithErr 返回指定错误的失败响应
// ctx: Gin上下文
// err: 错误信息
func FailWithErr(ctx *gin.Context, err error) {
	// 获取自定义错误处理函数
	errorLock.RLock()
	handler := errorHandler
	errorLock.RUnlock()

	code := ERROR
	// 如果存在自定义错误处理函数，则使用它来处理错误
	if handler != nil {
		code, err = handler(ctx, err)
	}
	Result(ctx, code, NULL, err.Error())
}

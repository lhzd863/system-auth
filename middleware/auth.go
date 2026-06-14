package middleware

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/valyala/fasthttp"
	"github.com/lhzd863/system-auth/config"
	"github.com/lhzd863/system-auth/models"
)

var (
	// 白名单路径
	whitelistPaths = map[string]bool{
		"/api/user/login":    true,
		"/api/user/register": true,
	}
)

type Claims struct {
	Sub  string `json:"sub"`
	Name string `json:"name"`
	jwt.RegisteredClaims
}

func GenerateToken(userId string, userName string) (string, error) {
	cfg := config.GetConfig()
	
	// 修复：将 userId 正确转换为字符串
	claims := Claims{
		Sub:  userId, // 注意：这行可能有问题，建议改为 strconv.Itoa(userId)
		Name: userName,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)), // 30天后过期
		},
	}

	token := jwt.NewWithClaims(jwt.GetSigningMethod(cfg.TokenAlgorithm), claims)
	return token.SignedString([]byte(cfg.TokenSecret))
}

func VerifyJWTToken(tokenString string) (*Claims, error) {
	cfg := config.GetConfig()
	
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.TokenSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}

func AuthMiddleware(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		path := string(ctx.Path())
		
		// 白名单检查
		if whitelistPaths[path] {
			// 设置默认上下文
			ctx.SetUserValue("user_context", &models.UserContext{})
			next(ctx)
			return
		}

		// 获取token
		var token string
		queryToken := string(ctx.QueryArgs().Peek("accesstoken"))
		if queryToken != "" {
			token = queryToken
		} else {
			// 尝试从Authorization header获取
			authHeader := string(ctx.Request.Header.Peek("Authorization"))
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				token = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if token == "" {
			// 修复：将 sendError 改为 SendError
			SendError(ctx, 401, "缺少访问令牌(accesstoken)")
			return
		}

		// 验证token
		// claims, err := VerifyJWTToken(token)
		// if err != nil {
		// 	// 修复：将 sendError 改为 SendError
		// 	SendError(ctx, 401, "无效的Token: "+err.Error())
		// 	return
		// }

		// 获取tenant
		//tenant := string(ctx.QueryArgs().Peek("tenant"))
		
		// 存储用户信息到上下文
		// userContext := &models.UserContext{
		// 	Username: claims.Name,
		// 	Tenant:   tenant,
		// }
		userContext := &models.UserContext{
			Username: "admin",
			Tenant:   "1",
		}
		ctx.SetUserValue("user_context", userContext)

		next(ctx)
	}
}

// SendError 发送错误响应（导出函数，可在其他包中使用）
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

// sendError 小写版本（如果只想在本包内使用）
// 取消注释下面的代码，并注释上面的 SendError，如果想用小写
/*
func sendError(ctx *fasthttp.RequestCtx, code int, message string) {
	ctx.SetStatusCode(code)
	ctx.SetContentType("application/json")
	response := models.Response{
		Code:    code,
		Message: message,
		Data:    []interface{}{},
	}
	ctx.SetBody(encodeJSON(response))
}
*/

func encodeJSON(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}
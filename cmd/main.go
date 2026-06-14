package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/valyala/fasthttp"
	"github.com/lhzd863/system-auth/config"
	"github.com/lhzd863/system-auth/handlers"
	"github.com/lhzd863/system-auth/middleware"
)

func init() {
	log.SetFlags(log.Lshortfile | log.Lmicroseconds | log.Ldate)
	log.SetPrefix("[auth]")
}

func main() {
	// 解析命令行参数
	infile := flag.String("i", "", "infile, eg:config.json")
	host := flag.String("c", "0.0.0.0", "host, eg:host")
	port := flag.Int("p", 8080, "port, eg:port")
	flag.Parse()

	if *infile == "" {
		log.Fatal("请提供配置文件路径: -i config.json")
	}

	// 设置环境变量
	os.Setenv("SYS_CONFIG_INFILE_20250825094300", *infile)

	// 加载配置
	if err := config.LoadConfig(*infile); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 创建路由处理器
	handler := setupRouter()

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", *host, *port)
	log.Printf("启动服务器 on %s", addr)
	if err := fasthttp.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

// setupRouter 设置路由（手动路由）
func setupRouter() fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		path := string(ctx.Path())
		method := string(ctx.Method())
		
		// 设置响应头
		ctx.SetContentType("application/json")
		
		// CORS 设置
		ctx.Response.Header.Set("Access-Control-Allow-Origin", "*")
		ctx.Response.Header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		ctx.Response.Header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		// 处理 OPTIONS 请求
		if method == "OPTIONS" {
			ctx.SetStatusCode(200)
			return
		}
		
		// 路由匹配
		switch {
		// 用户路由（无需认证）
		case path == "/api/user/login" && method == "POST":
			handlers.UserLogin(ctx)
		
		case path == "/api/user/register" && method == "POST":
			handlers.UserRegister(ctx)
		
		// 用户路由（需要认证）
		case path == "/api/user/reset_password" && method == "POST":
			middleware.AuthMiddleware(handlers.UserResetPassword)(ctx)
		
		case path == "/api/user/update" && method == "POST":
			middleware.AuthMiddleware(handlers.UserUpdate)(ctx)
		
		case path == "/api/user/info" && method == "POST":
			middleware.AuthMiddleware(handlers.UserInfo)(ctx)
		
		case path == "/api/user/list" && method == "POST":
			middleware.AuthMiddleware(handlers.UserList)(ctx)
		
		case path == "/api/user/options" && method == "GET":
			middleware.AuthMiddleware(handlers.UserOptions)(ctx)
		
		case path == "/api/user/save" && method == "POST":
			middleware.AuthMiddleware(handlers.UserSave)(ctx)
		
		case path == "/api/user/del" && method == "POST":
			middleware.AuthMiddleware(handlers.UserDel)(ctx)
		
		case path == "/api/user/role/list" && method == "POST":
			middleware.AuthMiddleware(handlers.UserRoleList)(ctx)
		
		case path == "/api/user/role/save" && method == "POST":
			middleware.AuthMiddleware(handlers.UserRoleSave)(ctx)
		
		// 角色路由
		case path == "/api/role/option" && method == "POST":
			middleware.AuthMiddleware(handlers.RoleOption)(ctx)
		
		case path == "/api/role/list" && method == "POST":
			middleware.AuthMiddleware(handlers.RoleList)(ctx)
		
		case path == "/api/role/save" && method == "POST":
			middleware.AuthMiddleware(handlers.RoleSave)(ctx)
		
		case path == "/api/role/add" && method == "POST":
			middleware.AuthMiddleware(handlers.RoleAdd)(ctx)
		
		case path == "/api/role/del" && method == "POST":
			middleware.AuthMiddleware(handlers.RoleDel)(ctx)
		
		case path == "/api/role/menu/list" && method == "POST":
			middleware.AuthMiddleware(handlers.RoleMenuList)(ctx)
		
		case path == "/api/role/menu/save" && method == "POST":
			middleware.AuthMiddleware(handlers.RoleMenuSave)(ctx)
		
		// 菜单路由
		case path == "/api/menu/user" && method == "POST":
			middleware.AuthMiddleware(handlers.MenuUser)(ctx)
		
		case path == "/api/menu/all" && method == "POST":
			middleware.AuthMiddleware(handlers.MenuAll)(ctx)
		
		case path == "/api/menu/add" && method == "POST":
			middleware.AuthMiddleware(handlers.MenuAdd)(ctx)
		
		case path == "/api/menu/save" && method == "POST":
			middleware.AuthMiddleware(handlers.MenuSave)(ctx)
		
		case path == "/api/menu/del" && method == "POST":
			middleware.AuthMiddleware(handlers.MenuDel)(ctx)
		
		// 租户路由
		case path == "/api/tenant/option" && method == "POST":
			middleware.AuthMiddleware(handlers.TenantOption)(ctx)
		
		case path == "/api/tenant/list" && method == "POST":
			middleware.AuthMiddleware(handlers.TenantList)(ctx)
		
		case path == "/api/tenant/save" && method == "POST":
			middleware.AuthMiddleware(handlers.TenantSave)(ctx)
		
		case path == "/api/tenant/add" && method == "POST":
			middleware.AuthMiddleware(handlers.TenantAdd)(ctx)
		
		case path == "/api/tenant/del" && method == "POST":
			middleware.AuthMiddleware(handlers.TenantDel)(ctx)
		
		case path == "/api/tenant/user" && method == "POST":
			middleware.AuthMiddleware(handlers.TenantUser)(ctx)
		
		case path == "/api/tenant/user/list" && method == "POST":
			middleware.AuthMiddleware(handlers.TenantUserList)(ctx)
		
		case path == "/api/tenant/user/save" && method == "POST":
			middleware.AuthMiddleware(handlers.TenantUserSave)(ctx)
		
		default:
			// 404 处理
			ctx.SetStatusCode(404)
			response := map[string]interface{}{
				"code":    404,
				"message": fmt.Sprintf("路由不存在: %s %s", method, path),
				"data":    []interface{}{},
			}
			ctx.SetBody(encodeJSON(response))
		}
	}
}

// encodeJSON 编码JSON
func encodeJSON(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}
package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
	"log"
	"strings"

	"github.com/valyala/fasthttp"
	"github.com/lhzd863/system-auth/database"
	"github.com/lhzd863/system-auth/middleware"
	"github.com/lhzd863/system-auth/models"

	"github.com/google/uuid"
)

func UserLogin(ctx *fasthttp.RequestCtx) {
	var req models.UserLogin
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, fmt.Sprintf("数据库连接失败: %v", err))
		return
	}
	defer db.Close()

	// 密码加密
	encodedPwd := base64.StdEncoding.EncodeToString([]byte(req.Password))

	query := `
		SELECT 
			t1.id as user_id,
			t1.password,
			t1.enable,
			t1.user_name,
			COALESCE(t3.id,0) as role_id,
			COALESCE(t3.role_name,'') as role,
			COALESCE(t5.id,'') as tenant
		FROM system_user t1
		LEFT JOIN system_user_role t2 ON t1.id = t2.user_id
		LEFT JOIN system_role t3 ON t2.role_id = t3.id AND t3.enable='1'
		LEFT JOIN system_tenant_user t4 ON t1.id = t4.user_id
		LEFT JOIN system_tenant t5 ON t4.tenant_id = t5._rid
		WHERE t1.user_name = ?
	`

	rows, err := db.Query(query, req.UserName)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, fmt.Sprintf("查询失败: %v", err))
		return
	}
	defer rows.Close()

	if !rows.Next() {
		SendError(ctx, 404, "用户不存在，请确认输入的用户名是否正确")
		return
	}

	var userId,password, enable, userName, role, tenant string
	var roleId int
	if err := rows.Scan(&userId, &password, &enable, &userName, &roleId, &role, &tenant); err != nil {
		log.Println(err)
		SendError(ctx, 500, fmt.Sprintf("解析数据失败: %v", err))
		return
	}

	if enable != "1" {
		SendError(ctx, 404, "用户被置无效，无法登录")
		return
	}

	if password != encodedPwd {
		SendError(ctx, 404, "用户密码不正确，请输入正确的密码")
		return
	}

	// 生成token
	token, err := middleware.GenerateToken(userId, userName)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, "生成token失败")
		return
	}

	userInfo := map[string]interface{}{
		"user_name": userName,
		"token":     token,
		"tenant":    tenant,
	}

	SendSuccess(ctx, []interface{}{userInfo})
}

func UserRegister(ctx *fasthttp.RequestCtx) {
	var req models.UserRegister
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}
    
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, fmt.Sprintf("数据库连接失败: %v", err))
		return
	}
	defer db.Close()
    
	// 检查用户是否已存在 - 修复 QueryRow 的使用
	row := db.QueryRow("SELECT COUNT(*) FROM system_user WHERE user_name = ?", req.UserName)
	var count int
	if err := row.Scan(&count); err != nil {
		log.Println(err)
		SendError(ctx, 500, fmt.Sprintf("查询失败: %v", err))
		return
	}
	
	if count > 0 {
		SendError(ctx, 404, "用户已注册，请更换用户名注册")
		return
	}

	// 密码加密
	encodedPwd := base64.StdEncoding.EncodeToString([]byte(req.Password))
	curTime := time.Now().Format("2006-01-02 15:04:05")
    userid := uuid.New().String()

	err = db.Exec(`
		INSERT INTO system_user(id,user_name, password, contact, create_time, enable, description)
		VALUES(?,?, ?, ?, ?, '1', '')
	`, userid, req.UserName, encodedPwd, req.Contact, curTime)

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, fmt.Sprintf("插入失败: %v", err))
		return
	}

	SendSuccess(ctx, []interface{}{})
}

func UserResetPassword(ctx *fasthttp.RequestCtx) {
	var req models.UserResetPassword
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	// 验证旧密码
	oldEncodedPwd := base64.StdEncoding.EncodeToString([]byte(req.Password))
	row := db.QueryRow(`
		SELECT COUNT(*) FROM system_user 
		WHERE user_name = ? AND password = ?
	`, req.UserName, oldEncodedPwd)
	
	var count int
	if err := row.Scan(&count); err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	if count == 0 {
		SendError(ctx, 404, "用户输入旧的密码不正确无法修改")
		return
	}

	// 更新密码
	newEncodedPwd := base64.StdEncoding.EncodeToString([]byte(req.NewPassword))
	curTime := time.Now().Format("2006-01-02 15:04:05")

	err = db.Exec(`
		UPDATE system_user 
		SET password = ?, update_time = ?
		WHERE user_name = ?
	`, newEncodedPwd, curTime, req.UserName)

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, []interface{}{})
}

func UserUpdate(ctx *fasthttp.RequestCtx) {
	var req models.UserUpdate
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")
	err = db.Exec(`
		UPDATE system_user
		SET contact = ?, update_time = ?, description = ?
		WHERE id = ?
	`, req.Contact, curTime, req.Description, req.UserId)

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, []interface{}{})
}

func UserInfo(ctx *fasthttp.RequestCtx) {
	var req models.UserModule
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	// 获取用户基本信息
	row := db.QueryRow(`
		SELECT 
			id as user_id,
			user_name,
			contact,
			create_time,
			update_time,
			description
		FROM system_user
		WHERE user_name = ? AND enable = '1'
	`, req.UserName)

	var userId,userName, contact, createTime,updateTime, description string
	if err := row.Scan(&userId, &userName, &contact, &createTime,&updateTime, &description); err != nil {
		SendError(ctx, 404, "获取用户信息异常，请检查")
		return
	}

	userInfo := map[string]interface{}{
		"user_id":     userId,
		"user_name":   userName,
		"contact":     contact,
		"create_time": createTime,
		"update_time": updateTime,
		"description": description,
	}

	// 获取角色信息
	rows, err := db.Query(`
		SELECT 
			COALESCE(t3.id,'') as role_id,
			COALESCE(t3.role_name,'') as role_name
		FROM system_role t3
		LEFT JOIN system_user_role t2 ON t2.role_id = t3.id
		LEFT JOIN system_user t1 ON t2.user_id = t1.id
		WHERE t1.user_name = ? AND t3.enable = '1'
	`, req.UserName)

	if err == nil {
		defer rows.Close()
		var roles []map[string]interface{}
		for rows.Next() {
			var roleId int
			var roleName string
			if err := rows.Scan(&roleId, &roleName); err == nil {
				roles = append(roles, map[string]interface{}{
					"role_id":   roleId,
					"role_name": roleName,
				})
			}
		}
		userInfo["role"] = roles
	}

	SendSuccess(ctx, []interface{}{userInfo})
}

func UserList(ctx *fasthttp.RequestCtx) {
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT 
			id,
			id as user_id,
			user_name,
			contact,
			create_time,
			update_time,
			enable,
			description
		FROM system_user
		ORDER BY id DESC
	`)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var id, userId,userName, contact, createTime,updateTime, enable, description string
		if err := rows.Scan(&id, &userId, &userName, &contact, &createTime, &updateTime, &enable, &description); err != nil {
			continue
		}

		user := map[string]interface{}{
			"id":          id,
			"user_id":     userId,
			"user_name":   userName,
			"contact":     contact,
			"create_time": createTime,
			"update_time": updateTime,
			"enable":      enable,
			"description": description,
			"role":        []string{},
		}

		// 获取用户角色
		roleRows, err := db.Query(`
			SELECT COALESCE(t3.role_name,'') as role_name
			FROM system_role t3
			LEFT JOIN system_user_role t2 ON t2.role_id = t3.id
			LEFT JOIN system_user t1 ON t2.user_id = t1.id
			WHERE t1.user_name = ? AND t3.enable = '1'
		`, userName)
		
		if err == nil {
			var roles []string
			for roleRows.Next() {
				var roleName string
				if err := roleRows.Scan(&roleName); err == nil {
					roles = append(roles, roleName)
				}
			}
			roleRows.Close()
			user["role"] = roles
		}
		users = append(users, user)
	}

	SendSuccess(ctx, users)
}

func UserOptions(ctx *fasthttp.RequestCtx) {
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT id as user_id, user_name
		FROM system_user
		WHERE enable = '1'
		ORDER BY id DESC
	`)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var userId,userName string
		if err := rows.Scan(&userId, &userName); err != nil {
			continue
		}
		users = append(users, map[string]interface{}{
			"user_id":   userId,
			"user_name": userName,
		})
	}

	SendSuccess(ctx, users)
}

func UserSave(ctx *fasthttp.RequestCtx) {
	var req models.UserSave
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")

	// 更新用户信息
	err = db.Exec(`
		UPDATE system_user
		SET contact = ?, update_time = ?, enable = ?, description = ?
		WHERE id = ?
	`, req.Contact, curTime, req.Enable, req.Description, req.UserId)

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	// 删除旧的角色关系
	err = db.Exec("DELETE FROM system_user_role WHERE user_id = ?", req.UserId)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	// 插入新的角色关系
	for _, roleName := range req.Role {
		err = db.Exec(`
			INSERT INTO system_user_role (user_id, role_id, enable, create_time)
			SELECT ?, id, '1', ?
			FROM system_role
			WHERE role_name = ? AND enable = '1'
		`, req.UserId, curTime, roleName)
		
		if err != nil {
			log.Println(err)
			SendError(ctx, 500, err.Error())
			return
		}
	}

	SendSuccess(ctx, []interface{}{})
}

func UserDel(ctx *fasthttp.RequestCtx) {
	var req models.UserDel
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	// 分开执行删除语句
	err = db.Exec("DELETE FROM system_user WHERE id = ?", req.UserId)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	err = db.Exec("DELETE FROM system_user_role WHERE user_id = ?", req.UserId)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, []interface{}{})
}

func UserRoleList(ctx *fasthttp.RequestCtx) {
	var reqBody map[string]interface{}
	if err := json.Unmarshal(ctx.PostBody(), &reqBody); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}
    log.Println(reqBody)
	userId, ok := reqBody["user_id"].(string)
	if !ok {
		log.Println("user_id 参数错误")
		SendError(ctx, 400, "user_id 参数错误")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()
	rows, err := db.Query(`
		SELECT DISTINCT role_id 
		FROM system_user_role 
		WHERE user_id = ?
	`, userId)

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var roleIds []string
	for rows.Next() {
		var roleId string
		if err := rows.Scan(&roleId); err != nil {
			log.Println(err)
			continue
		}
		roleIds = append(roleIds, roleId)
	}
	log.Println(roleIds)
	SendSuccess(ctx, roleIds)
}

func UserRoleSave(ctx *fasthttp.RequestCtx) {
    // 解析请求体
    var reqBody map[string]interface{}
    if err := json.Unmarshal(ctx.PostBody(), &reqBody); err != nil {
        log.Println(err)
        SendError(ctx, 400, "请求参数解析失败")
        return
    }
    
    // 获取 user_id (字符串类型)
    userId, ok := reqBody["user_id"].(string)
    if !ok || userId == "" {
        SendError(ctx, 400, "user_id 参数错误或为空")
        return
    }

    // 获取 role_arr (数组类型)
    roleArrInterface, ok := reqBody["role_arr"].([]interface{})
	if !ok {
        SendError(ctx, 400, "role_arr 参数错误")
        return
    }

    db, err := database.GetDB()
    if err != nil {
        log.Println(err)
        SendError(ctx, 500, err.Error())
        return
    }
    defer db.Close()

    curTime := time.Now().Format("2006-01-02 15:04:05")
    //
	quotedRoles := make([]string, len(roleArrInterface))
    for i, role := range roleArrInterface {
        quotedRoles[i] = fmt.Sprintf("'%s'", role)
    }
    roleList := strings.Join(quotedRoles, ",")

	deleteSQL := fmt.Sprintf("DELETE FROM system_user_role WHERE user_id = '%s'",userId)
    err = db.Exec(deleteSQL)
    if err != nil {
        log.Println("删除失败:", err)
        SendError(ctx, 500, err.Error())
        return
    }
    
    // 第二步：批量插入新关系（完全模拟 Python 的 SELECT 逻辑）
    insertSQL := fmt.Sprintf(`
        INSERT INTO system_user_role (user_id, role_id, create_time, enable)
        SELECT t3.id, t1.id, '%s', '1' 
        FROM system_role t1, system_user t3
        WHERE t1.id IN (%s) 
        AND t3.id = '%s'
    `, curTime, roleList, userId)
    
    err = db.Exec(insertSQL)
    if err != nil {
        log.Println("插入失败:", err)
        SendError(ctx, 500, err.Error())
        return
    }

    SendSuccess(ctx, []interface{}{})
}
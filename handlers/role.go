package handlers

import (
	"encoding/json"
	"time"
	"log"

	"github.com/valyala/fasthttp"
	"github.com/lhzd863/system-auth/database"
	"github.com/lhzd863/system-auth/models"

	"github.com/google/uuid"
)

func RoleOption(ctx *fasthttp.RequestCtx) {
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT 
			t1.id as id,
			t1.id as role_id,
			t1.role_name 
		FROM system_role t1
		WHERE t1.enable = '1'
	`)
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var roles []map[string]interface{}
	for rows.Next() {
		var id,roleId, roleName string
		if err := rows.Scan(&id, &roleId, &roleName); err != nil {
			log.Println(err)
			continue
		}
		roles = append(roles, map[string]interface{}{
			"id":        id,
			"role_id":   roleId,
			"role_name": roleName,
		})
	}

	sendSuccess(ctx, roles)
}

func RoleList(ctx *fasthttp.RequestCtx) {
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT 
			t1.id as role_id,
			t1.role_name,
			t1.description,
			t1.enable,
			t1.create_time,
			t1.update_time
		FROM system_role t1
		ORDER BY t1.id DESC
	`)
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var roles []map[string]interface{}
	for rows.Next() {
		var roleId,roleName, description, enable, createTime, updateTime string
		if err := rows.Scan(&roleId, &roleName, &description, &enable, &createTime, &updateTime); err != nil {
			log.Println(err)
			continue
		}
		roles = append(roles, map[string]interface{}{
			"role_id":     roleId,
			"role_name":   roleName,
			"description": description,
			"enable":      enable,
			"create_time": createTime,
			"update_time": updateTime,
		})
	}

	sendSuccess(ctx, roles)
}

func RoleSave(ctx *fasthttp.RequestCtx) {
	var req models.RoleSave
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		sendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")
	
	// 修复：db.Exec 只返回一个 error
	err = db.Exec(`
		UPDATE system_role
		SET update_time = ?, enable = ?, description = ?
		WHERE id = ?
	`, curTime, req.Enable, req.Description, req.RoleId)

	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}

	sendSuccess(ctx, []interface{}{})
}

func RoleAdd(ctx *fasthttp.RequestCtx) {
	var req models.RoleAdd
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		sendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")
	roleId := uuid.New().String()
	// 修复：db.Exec 只返回一个 error
	err = db.Exec(`
		INSERT INTO system_role(id,role_name, create_time, enable, description)
		VALUES(?, ?, ?, '1', ?)
	`, roleId,req.RoleName, curTime, req.Description)

	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}

	sendSuccess(ctx, []interface{}{})
}

func RoleDel(ctx *fasthttp.RequestCtx) {
	var req models.RoleDel
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		sendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	// 修复：每条 Exec 只返回一个 error
	err = db.Exec(`DELETE FROM system_role WHERE id = ?`, req.RoleId)
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}

	err = db.Exec(`DELETE FROM system_role_menu WHERE role_id = ?`, req.RoleId)
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}

	err = db.Exec(`DELETE FROM system_user_role WHERE role_id = ?`, req.RoleId)
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}

	sendSuccess(ctx, []interface{}{})
}

func RoleMenuList(ctx *fasthttp.RequestCtx) {
	var req models.MenuRoleModule
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		sendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT DISTINCT menu_id FROM system_role_menu WHERE role_id = ?
	`, req.RoleId)

	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var menuIds []int
	for rows.Next() {
		var menuId int
		if err := rows.Scan(&menuId); err != nil {
			continue
		}
		menuIds = append(menuIds, menuId)
	}

	sendSuccess(ctx, menuIds)
}

func RoleMenuSave(ctx *fasthttp.RequestCtx) {
	var req models.RoleMenuSave
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		sendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")

	// 删除旧关系
	err = db.Exec("DELETE FROM system_role_menu WHERE role_id = ?", req.RoleId)
	if err != nil {
		log.Println(err)
		sendError(ctx, 500, err.Error())
		return
	}

	// 构建插入语句
	for _, menuId := range req.MenuArr {
		err = db.Exec(`
			INSERT INTO system_role_menu (menu_id, role_id, create_time, enable)
			VALUES (?, ?, ?, '1')
		`, menuId, req.RoleId, curTime)
		
		if err != nil {
			log.Println(err)
			sendError(ctx, 500, err.Error())
			return
		}
	}

	sendSuccess(ctx, []interface{}{})
}
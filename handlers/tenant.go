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

func TenantOption(ctx *fasthttp.RequestCtx) {
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT id as tenant_id, tenant_name
		FROM system_tenant
		WHERE enable = '1'
	`)

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var tenants []map[string]interface{}
	for rows.Next() {
		var tenantId,tenantName string
		if err := rows.Scan(&tenantId, &tenantName); err != nil {
			log.Println(err)
			continue
		}
		log.Println(tenantId)
		tenants = append(tenants, map[string]interface{}{
			"tenant_id":   tenantId,
			"tenant_name": tenantName,
		})
	}

	SendSuccess(ctx, tenants)
}

func TenantList(ctx *fasthttp.RequestCtx) {
	db, err := database.GetDB()
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT 
			id as tenant_id,
			tenant_name,
			enable,
			create_time,
			update_time,
			description
		FROM system_tenant
		ORDER BY create_time DESC
	`)

	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var tenants []map[string]interface{}
	for rows.Next() {
		var tenantId, tenantName, enable, createTime, updateTime, description string
		if err := rows.Scan(&tenantId, &tenantName, &enable, &createTime, &updateTime, &description); err != nil {
			continue
		}
		tenants = append(tenants, map[string]interface{}{
			"tenant_id":   tenantId,
			"tenant_name": tenantName,
			"enable":      enable,
			"create_time": createTime,
			"update_time": updateTime,
			"description": description,
		})
	}

	SendSuccess(ctx, tenants)
}

func TenantSave(ctx *fasthttp.RequestCtx) {
	var req map[string]interface{}
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		SendError(ctx, 400, "请求参数解析失败")
		return
	}
    // log.Println(req)
	db, err := database.GetDB()
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")
	
	err = db.Exec(`
		UPDATE system_tenant
		SET tenant_name = ?, description = ?, enable = ?, update_time = ?
		WHERE id = ?
	`, req["tenant_name"], req["description"], req["enable"], curTime, req["tenant_id"])

	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, []interface{}{})
}

func TenantAdd(ctx *fasthttp.RequestCtx) {
	var req map[string]interface{}
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")
	
	// 生成租户ID
	tenantId := uuid.New().String()
	
	err = db.Exec(`
		INSERT INTO system_tenant(id, tenant_name, enable, create_time)
		VALUES(?, ?, '1', ?)
	`, tenantId, req["tenant_name"], curTime)

	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, map[string]interface{}{
		"tenant_id": tenantId,
	})
}

func TenantDel(ctx *fasthttp.RequestCtx) {
	var req map[string]interface{}
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	tenantId := req["tenant_id"].(string)
	
	// 删除租户
	err = db.Exec("DELETE FROM system_tenant WHERE id = ?", tenantId)
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}

	// 删除租户用户关联
	err = db.Exec("DELETE FROM system_tenant_user WHERE tenant_id = ?", tenantId)
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, []interface{}{})
}

func TenantUser(ctx *fasthttp.RequestCtx) {
	var req map[string]interface{}
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		select 
         t1.id as tenant_id
        ,t1.tenant_name 
        from system_tenant t1
        left join
           system_tenant_user t2
        on t1.id = t2.tenant_id
        left join
           system_user t3
        on t3.id = t2.user_id
        where t1.enable = '1'
        and t3.user_name = ?
	`, req["user_name"].(string))

	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var tenantId,tenantName string
		if err := rows.Scan(&tenantId, &tenantName); err != nil {
			continue
		}
		users = append(users, map[string]interface{}{
			"tenant_id":   tenantId,
			"tenant_name": tenantName,
		})
	}

	SendSuccess(ctx, users)
}

func TenantUserList(ctx *fasthttp.RequestCtx) {
	var req map[string]interface{}
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	tenantId := req["tenant_id"].(string)
	
	rows, err := db.Query(`
		SELECT 
			t1.user_id,
			t2.user_name
		FROM system_tenant_user t1
		LEFT JOIN system_user t2 ON t1.user_id = t2.id
		WHERE t1.tenant_id = ?
	`, tenantId)

	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var userIds []string
	for rows.Next() {
		var userId,userName string
		if err := rows.Scan(&userId, &userName); err != nil {
			continue
		}
		userIds = append(userIds, userId)
	}

	SendSuccess(ctx, userIds)
}

func TenantUserSave(ctx *fasthttp.RequestCtx) {
	var req models.TenantUserSave
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		SendError(ctx, 400, "请求参数解析失败")
		return
	}

	db, err := database.GetDB()
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")

	// 删除旧关系
	err = db.Exec("DELETE FROM system_tenant_user WHERE tenant_id = ?", req.TenantId)
	if err != nil {
		SendError(ctx, 500, err.Error())
		return
	}

	// 插入新关系
	for _, userId := range req.UserArr {
		err = db.Exec(`
			INSERT INTO system_tenant_user (tenant_id, user_id, create_time)
			VALUES (?, ?, ?)
		`, req.TenantId, userId, curTime)
		
		if err != nil {
			SendError(ctx, 500, err.Error())
			return
		}
	}

	SendSuccess(ctx, []interface{}{})
}
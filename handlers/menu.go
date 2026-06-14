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

func MenuUser(ctx *fasthttp.RequestCtx) {
	var req models.MenuUserModule
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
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

	// 1. 查询顶级菜单（pid = 0）
	topMenus, err := getTopMenus(db, req.UserName)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	// 2. 构建树形结构
	result := buildMenuTree(db, req.UserName, topMenus)

	SendSuccess(ctx, result)
}

// 获取顶级菜单
func getTopMenus(db *database.RqliteDB, userName string) ([]map[string]interface{}, error) {
	query := `
		SELECT DISTINCT
			t1.id,
			t1.id as menu_id,
			COALESCE(t1.path, '') as path,
			COALESCE(t1.meta_title, '') as meta_title,
			COALESCE(t1.meta_icon, '') as meta_icon,
			COALESCE(t1.meta_title, '') as label,
			COALESCE(t1.meta_title, '') as name,
			COALESCE(t1.seq, 999) as seq,
			COALESCE(t1.enable, '0') as enable,
			COALESCE(t1.pid, '0') as pid,
			COALESCE(t1.description, '') as description
		FROM system_menu t1
		LEFT JOIN system_role_menu t2 ON t1.id = t2.menu_id
		LEFT JOIN system_user_role t3 ON t2.role_id = t3.role_id
		LEFT JOIN system_user t4 ON t3.user_id = t4.id
		WHERE t4.user_name = ?
			AND COALESCE(t1.pid, '0') = '0'
			AND t1.enable = '1'
		ORDER BY t1.seq ASC
	`

	rows, err := db.Query(query, userName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var menus []map[string]interface{}
	for rows.Next() {
		var id, menu_id, path, meta_title, meta_icon, label, name, seq, enable, pid, description string
		if err := rows.Scan(&id, &menu_id, &path, &meta_title, &meta_icon, &label, &name, &seq, &enable, &pid, &description); err != nil {
			continue
		}
		menu := map[string]interface{}{
			"id":          id,
			"menu_id":     menu_id,
			"path":        path,
			"meta_title":  meta_title,
			"meta_icon":   meta_icon,
			"label":       label,
			"name":        name,
			"seq":         seq,
			"enable":      enable,
			"pid":         pid,
			"description": description,
		}
		menus = append(menus, menu)
	}
	return menus, nil
}

// 获取子菜单
func getChildMenus(db *database.RqliteDB, userName string, parentId string) ([]map[string]interface{}, error) {
	query := `
		SELECT DISTINCT
			t1.id,
			t1.id as menu_id,
			COALESCE(t1.path, '') as path,
			COALESCE(t1.meta_title, '') as meta_title,
			COALESCE(t1.meta_icon, '') as meta_icon,
			COALESCE(t1.meta_title, '') as label,
			COALESCE(t1.seq, 999) as seq,
			COALESCE(t1.enable, '0') as enable,
			COALESCE(t1.pid, '0') as pid,
			COALESCE(t1.description, '') as description
		FROM system_menu t1
		LEFT JOIN system_role_menu t2 ON t1.id = t2.menu_id
		LEFT JOIN system_user_role t3 ON t2.role_id = t3.role_id
		LEFT JOIN system_user t4 ON t3.user_id = t4.id
		WHERE t4.user_name = ?
			AND t1.pid = ?
			AND t1.enable = '1'
		ORDER BY t1.seq ASC
	`

	rows, err := db.Query(query, userName, parentId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var menus []map[string]interface{}
	for rows.Next() {
		var id, menu_id, path, meta_title, meta_icon, label, seq, enable, pid, description string
		if err := rows.Scan(&id, &menu_id, &path, &meta_title, &meta_icon, &label, &seq, &enable, &pid, &description); err != nil {
			continue
		}
		menu := map[string]interface{}{
			"id":          id,
			"menu_id":     menu_id,
			"path":        path,
			"meta_title":  meta_title,
			"meta_icon":   meta_icon,
			"label":       label,
			"seq":         seq,
			"enable":      enable,
			"pid":         pid,
			"description": description,
		}
		menus = append(menus, menu)
	}
	return menus, nil
}

// 构建菜单树
func buildMenuTree(db *database.RqliteDB, userName string, topMenus []map[string]interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)

	for _, parent := range topMenus {
		// 查询子菜单
		childMenus, _ := getChildMenus(db, userName, parent["id"].(string))

		// 构建子菜单数组
		children := make([]map[string]interface{}, 0)
		for _, child := range childMenus {
			// 处理子菜单的 meta 对象
			// meta := map[string]interface{}{
			// 	"title": child["meta_title"],
			// 	"icon":  child["meta_icon"],
			// }
			// delete(child, "meta_title")
			// delete(child, "meta_icon")
			// child["meta"] = meta
			child["children"] = []interface{}{}
			children = append(children, child)
		}

		// 处理父菜单的 meta 对象
		// meta := map[string]interface{}{
		// 	"title": parent["meta_title"],
		// 	"icon":  parent["meta_icon"],
		// }
		// delete(parent, "meta_title")
		// delete(parent, "meta_icon")
		// parent["meta"] = meta
		parent["children"] = children
		result = append(result, parent)
	}

	return result
}

func MenuAll1(ctx *fasthttp.RequestCtx) {
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT 
			id as menu_id,
			path,
			pid,
			meta_title,
			meta_icon,
			description,
			enable,
			seq
		FROM system_menu
		ORDER BY seq ASC
	`)

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	var menus []map[string]interface{}
	for rows.Next() {
		var menu_id,path, pid, meta_title, meta_icon, description, enable, seq string
		if err := rows.Scan(&menu_id, &path, &pid, &meta_title, &meta_icon, &description, &enable, &seq); err != nil {
			continue
		}
		menus = append(menus, map[string]interface{}{
			"menu_id":    menu_id,
			"path":  path,
			"pid":  pid,
			"meta_title":  meta_title,
			"meta_icon":  meta_icon,
			"description": description,
			"enable":     enable,
			"seq":       seq,
		})
	}

	SendSuccess(ctx, menus)
}

func MenuAll(ctx *fasthttp.RequestCtx) {
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	// 一次性查询所有菜单，避免N+1问题
	rows, err := db.Query(`
		SELECT 
			id,
			COALESCE(pid, '0') as pid,
			COALESCE(path, '') as path,
			COALESCE(meta_title, '') as meta_title,
			COALESCE(meta_icon, '') as meta_icon,
			COALESCE(seq, 999) as seq,
			COALESCE(enable, '0') as enable,
			COALESCE(description, '') as description
		FROM system_menu
		ORDER BY seq ASC
	`)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer rows.Close()

	// 定义菜单结构体
	type Menu struct {
		ID          string                 `json:"id"`
		MenuID      string                 `json:"menu_id"`
		Path        string                 `json:"path"`
		Pid         string                 `json:"pid"`
		MetaTitle   string                 `json:"meta_title"`
		MetaIcon    string                 `json:"meta_icon"`
		Label       string                 `json:"label"`
		Seq         int                    `json:"seq"`
		Enable      string                 `json:"enable"`
		Description string                 `json:"description"`
		Children    []*Menu                `json:"children,omitempty"`
	}

	// 存储所有菜单，id -> menu指针
	menuMap := make(map[string]*Menu)
	var allMenus []*Menu

	// 扫描数据
	for rows.Next() {
		var seq int
		var id, pid, path, metaTitle, metaIcon,  enable, description string
		if err := rows.Scan(&id, &pid, &path, &metaTitle, &metaIcon, &seq, &enable, &description); err != nil {
			log.Println("scan error:", err)
			continue
		}
		
		menu := &Menu{
			ID:          id,
			MenuID:      id,
			Path:        path,
			Pid:         pid,
			MetaTitle:   metaTitle,
			MetaIcon:    metaIcon,
			Seq:         seq,
			Enable:      enable,
			Description: description,
			Children: []*Menu{},
		}
		menuMap[id] = menu
		allMenus = append(allMenus, menu)
	}

	// 构建树形结构
	var rootMenus []*Menu
	for _, menu := range allMenus {
		// 查找顶级菜单（pid为0或者pid不在菜单列表中，对应Python中的条件）
		pid := menu.Pid
		if pid == "0" {
			rootMenus = append(rootMenus, menu)
		} else if parent, exists := menuMap[pid]; exists {
			parent.Children = append(parent.Children, menu)
		} else {
			// 父级不存在，也作为顶级菜单（对应Python的not in子查询）
			rootMenus = append(rootMenus, menu)
		}
	}

	// 构建最终返回数据（去除内部字段）
	type ResponseMenu struct {
		ID          string            `json:"id"`
		MenuID      string            `json:"menu_id"`
		Path        string            `json:"path"`
		MetaTitle       string        `json:"meta_title"`
		MetaIcon       string         `json:"meta_icon"`
		Seq         int               `json:"seq"`
		Enable      string            `json:"enable"`
		Pid         string            `json:"pid"`
		Description string            `json:"description"`
		Children    []ResponseMenu    `json:"children,omitempty"`
	}

	var buildResponse func(*Menu) ResponseMenu
	buildResponse = func(m *Menu) ResponseMenu {
		resp := ResponseMenu{
			ID:          m.ID,
			MenuID:      m.MenuID,
			Path:        m.Path,
			MetaTitle:   m.MetaTitle,
			MetaIcon:    m.MetaIcon,
			Seq:         m.Seq,
			Enable:      m.Enable,
			Pid:         m.Pid,
			Description: m.Description,
			Children:    []ResponseMenu{},
		}
		for _, child := range m.Children {
			resp.Children = append(resp.Children, buildResponse(child))
		}
		return resp
	}

	var result []ResponseMenu
	for _, root := range rootMenus {
		result = append(result, buildResponse(root))
	}

	SendSuccess(ctx, result)
}

func MenuAdd(ctx *fasthttp.RequestCtx) {
	var req map[string]interface{}
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}
    log.Println(req)
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")
	menuid := uuid.New().String()

	err = db.Exec(`
		INSERT INTO system_menu(id,meta_title,create_time,pid,seq,enable)
		VALUES(?, ?, ?, ?, 999, '1')
	`, menuid,req["title"], curTime, req["pid"])

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, []interface{}{})
}

func MenuSave(ctx *fasthttp.RequestCtx) {
	var req map[string]interface{}
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		log.Println(err)
		SendError(ctx, 400, "请求参数解析失败")
		return
	}
    //log.Println(req)
	db, err := database.GetDB()
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}
	defer db.Close()

	curTime := time.Now().Format("2006-01-02 15:04:05")
	
	err = db.Exec(`
		UPDATE system_menu
		SET meta_title = ?, meta_icon = ?, pid = ?, path = ?, description = ?, enable = ?, seq = ?, update_time = ?
		WHERE id = ?
	`, req["meta_title"], req["meta_icon"], req["pid"], req["path"], req["description"], req["enable"], req["seq"], curTime, req["menu_id"])

	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, []interface{}{})
}

func MenuDel(ctx *fasthttp.RequestCtx) {
	var req models.MenuDelModule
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

	// 删除菜单
	err = db.Exec("DELETE FROM system_menu WHERE id = ?", req.MenuId)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	// 删除角色菜单关联
	err = db.Exec("DELETE FROM system_role_menu WHERE menu_id = ?", req.MenuId)
	if err != nil {
		log.Println(err)
		SendError(ctx, 500, err.Error())
		return
	}

	SendSuccess(ctx, []interface{}{})
}
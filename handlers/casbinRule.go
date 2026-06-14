package handlers
import (
    
    rqliteadapter "github.com/edomosystems/rqlite-adapter"
    "github.com/casbin/casbin/v3"
)

func InitEnforcer() (*casbin.Enforcer, error) {
    // 创建 RQLite 适配器，指向 RQLite 节点的 HTTP API 地址
    adapter := rqliteadapter.NewAdapter("http://localhost:4001")
    
    // 创建 Enforcer，第三个参数 false 表示不自动保存（稍后优化）
    e, err := casbin.NewEnforcer("model.conf", adapter, false)
    if err != nil {
        return nil, err
    }
    
    // 加载策略
    if err := e.LoadPolicy(); err != nil {
        return nil, err
    }
    
    return e, nil
}
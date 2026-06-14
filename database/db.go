package database

import (
	"context"
	"fmt"
	"log"
	"sync"

	rqlitehttp "github.com/rqlite/rqlite-go-http"
	"github.com/lhzd863/system-auth/config"
)

// 导入 rqlite 包中的类型
type QueryResult = rqlitehttp.QueryResult

type RqliteClient struct {
	client *rqlitehttp.Client
	mu     sync.RWMutex
}

var (
	rqliteClient *RqliteClient
	once         sync.Once
)

// GetClient 获取 rqlite 客户端实例
func GetClient() (*RqliteClient, error) {
	var err error
	once.Do(func() {
		cfg := config.GetConfig()
		
		url := fmt.Sprintf("http://%s:%d", cfg.MetaHost, cfg.MetaPort)
		
		client, createErr := rqlitehttp.NewClient(url, nil)
		if createErr != nil {
			err = fmt.Errorf("创建 rqlite 客户端失败: %v", createErr)
			return
		}
		
		if cfg.RqliteUsername != "" && cfg.RqlitePassword != "" {
			client.SetBasicAuth(cfg.RqliteUsername, cfg.RqlitePassword)
		}
		
		rqliteClient = &RqliteClient{
			client: client,
		}
		log.Printf("成功连接到 rqlite: %s", url)
	})
	
	if err != nil {
		return nil, err
	}
	return rqliteClient, nil
}

// Execute 执行写操作
func (rc *RqliteClient) Execute(ctx context.Context, statements []SQLStatement) (*rqlitehttp.ExecuteResponse, error) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	
	sqlStatements := make(rqlitehttp.SQLStatements, len(statements))
	for i, stmt := range statements {
		sqlStatements[i] = &rqlitehttp.SQLStatement{
			SQL:              stmt.SQL,
			PositionalParams: stmt.PositionalParams,
		}
	}
	
	return rc.client.Execute(ctx, sqlStatements, nil)
}

// ExecuteSingle 执行单条写操作
func (rc *RqliteClient) ExecuteSingle(ctx context.Context, sql string, args ...any) (*rqlitehttp.ExecuteResponse, error) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	
	statements := rqlitehttp.SQLStatements{
		&rqlitehttp.SQLStatement{
			SQL:              sql,
			PositionalParams: args,
		},
	}
	
	return rc.client.Execute(ctx, statements, nil)
}

// Query 执行查询操作
func (rc *RqliteClient) Query(ctx context.Context, statements []SQLStatement) (*rqlitehttp.QueryResponse, error) {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	
	sqlStatements := make(rqlitehttp.SQLStatements, len(statements))
	for i, stmt := range statements {
		sqlStatements[i] = &rqlitehttp.SQLStatement{
			SQL:              stmt.SQL,
			PositionalParams: stmt.PositionalParams,
		}
	}
	
	return rc.client.Query(ctx, sqlStatements, nil)
}

// QuerySingle 执行单条查询操作
func (rc *RqliteClient) QuerySingle(ctx context.Context, sql string, args ...any) (*rqlitehttp.QueryResponse, error) {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	
	statements := rqlitehttp.SQLStatements{
		&rqlitehttp.SQLStatement{
			SQL:              sql,
			PositionalParams: args,
		},
	}
	
	return rc.client.Query(ctx, statements, nil)
}

// SQLStatement 定义 SQL 语句结构
type SQLStatement struct {
	SQL              string
	PositionalParams []any
}

// RqliteDB 兼容 database/sql 接口的包装器
type RqliteDB struct {
	client *RqliteClient
	ctx    context.Context
}

func GetDB() (*RqliteDB, error) {
	client, err := GetClient()
	if err != nil {
		return nil, err
	}
	
	return &RqliteDB{
		client: client,
		ctx:    context.Background(),
	}, nil
}

// Exec 执行 SQL
func (db *RqliteDB) Exec(query string, args ...interface{}) error {
	_, err := db.client.ExecuteSingle(db.ctx, query, args...)
	return err
}

// Query 执行查询
func (db *RqliteDB) Query(query string, args ...interface{}) (*RqliteRows, error) {
	resp, err := db.client.QuerySingle(db.ctx, query, args...)
	if err != nil {
		return nil, err
	}
	
	rows := &RqliteRows{
		response: resp,
		index:    0,
	}
	
	// 立即初始化，提前捕获错误
	if err := rows.init(); err != nil {
		return nil, err
	}
	
	return rows, nil
}

// QueryRow 查询单行
func (db *RqliteDB) QueryRow(query string, args ...interface{}) *RqliteRow {
	resp, err := db.client.QuerySingle(db.ctx, query, args...)
	
	if err != nil {
		return &RqliteRow{err: err}
	}
	
	row := &RqliteRow{
		response: resp,
	}
	
	// 立即初始化
	if err := row.init(); err != nil {
		log.Printf("QueryRow init error: %v", err)
		row.err = err
	}
	
	return row
}

// Close 关闭连接
func (db *RqliteDB) Close() error {
	return nil
}

// RqliteRows 实现 database/sql 的 Rows 接口
type RqliteRows struct {
	response *rqlitehttp.QueryResponse
	index    int
	columns  []string
	values   [][]interface{}
}

// init 初始化并解析响应数据
func (r *RqliteRows) init() error {
	if r.response == nil {
		return fmt.Errorf("响应为空")
	}
	
	// 关键修复：直接断言为 []QueryResult 类型
	results, ok := r.response.Results.([]QueryResult)
	if !ok {
		log.Printf("Results 类型: %T", r.response.Results)
		return fmt.Errorf("Results 类型断言失败，实际类型: %T", r.response.Results)
	}
	
	if len(results) == 0 {
		return fmt.Errorf("没有查询结果")
	}
	
	// 获取第一个结果
	result := results[0]
	
	// 设置列名
	r.columns = result.Columns
	
	// 设置值
	r.values = result.Values
	
	return nil
}

// Next 移动到下一行
func (r *RqliteRows) Next() bool {
	if r.index < len(r.values) {
		r.index++
		return true
	}
	return false
}

// Scan 扫描当前行的数据
func (r *RqliteRows) Scan(dest ...interface{}) error {
	if r.index-1 < 0 || r.index-1 >= len(r.values) {
		return fmt.Errorf("索引超出范围")
	}
	
	row := r.values[r.index-1]
	for i, d := range dest {
		if i >= len(row) {
			break
		}
		
		if row[i] == nil {
			continue
		}
		
		// 类型转换
		switch v := row[i].(type) {
		case float64:
			switch dest := d.(type) {
			case *int:
				*dest = int(v)
			case *int64:
				*dest = int64(v)
			case *string:
				*dest = fmt.Sprintf("%v", v)
			case *interface{}:
				*dest = v
			}
		case string:
			switch dest := d.(type) {
			case *string:
				*dest = v
			case *int:
				fmt.Sscanf(v, "%d", dest)
			case *int64:
				fmt.Sscanf(v, "%d", dest)
			case *interface{}:
				*dest = v
			}
		case bool:
			if dest, ok := d.(*bool); ok {
				*dest = v
			}
		default:
			if dest, ok := d.(*interface{}); ok {
				*dest = v
			}
		}
	}
	
	return nil
}

// Close 关闭 rows
func (r *RqliteRows) Close() error {
	return nil
}

// Columns 返回列名
func (r *RqliteRows) Columns() []string {
	return r.columns
}

// Err 返回错误
func (r *RqliteRows) Err() error {
	return nil
}

// RqliteRow 实现单行查询
type RqliteRow struct {
	response *rqlitehttp.QueryResponse
	err      error
	values   []interface{}
}

// init 初始化单行数据
func (r *RqliteRow) init() error {
	if r.err != nil {
		return r.err
	}
	
	if r.response == nil {
		return fmt.Errorf("响应为空")
	}
	
	// 关键修复：直接断言为 []QueryResult 类型
	results, ok := r.response.Results.([]QueryResult)
	if !ok {
		log.Printf("Results 类型: %T", r.response.Results)
		return fmt.Errorf("Results 类型断言失败，实际类型: %T", r.response.Results)
	}
	
	if len(results) == 0 {
		return fmt.Errorf("没有查询结果")
	}
	
	result := results[0]
	
	if len(result.Values) == 0 {
		return fmt.Errorf("没有找到数据")
	}
	
	r.values = result.Values[0]
	return nil
}

// Scan 扫描单行数据
func (r *RqliteRow) Scan(dest ...interface{}) error {
	if err := r.init(); err != nil {
		return err
	}
	
	for i, d := range dest {
		if i >= len(r.values) {
			break
		}
		
		if r.values[i] == nil {
			continue
		}
		
		switch v := r.values[i].(type) {
		case float64:
			switch dest := d.(type) {
			case *int:
				*dest = int(v)
			case *int64:
				*dest = int64(v)
			case *string:
				*dest = fmt.Sprintf("%v", v)
			case *interface{}:
				*dest = v
			}
		case string:
			switch dest := d.(type) {
			case *string:
				*dest = v
			case *int:
				fmt.Sscanf(v, "%d", dest)
			case *int64:
				fmt.Sscanf(v, "%d", dest)
			case *interface{}:
				*dest = v
			}
		case bool:
			if dest, ok := d.(*bool); ok {
				*dest = v
			}
		default:
			if dest, ok := d.(*interface{}); ok {
				*dest = v
			}
		}
	}
	
	return nil
}
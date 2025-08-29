package utils

import (
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/go-xorm/xorm"
	"log_trace_demo/common/config"
)

// InitDB 初始化数据库连接
func InitDB(cfg config.DatabaseConfig) (*xorm.Engine, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
	)

	engine, err := xorm.NewEngine(cfg.Driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// 设置连接池
	engine.SetMaxOpenConns(100)
	engine.SetMaxIdleConns(20)

	// 启用日志
	engine.ShowSQL(true)
	engine.Logger().SetLevel(0)

	// 测试连接
	if err := engine.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	log.Println("Database connected successfully")
	return engine, nil
}

// SyncTables 同步数据表
func SyncTables(engine *xorm.Engine, models ...interface{}) error {
	for _, model := range models {
		if err := engine.Sync2(model); err != nil {
			return fmt.Errorf("failed to sync table for %T: %v", model, err)
		}
	}
	log.Println("Database tables synced successfully")
	return nil
}

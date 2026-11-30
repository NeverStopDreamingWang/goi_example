package mysqldb

import (
	"database/sql"
	"time"

	"github.com/NeverStopDreamingWang/goi/v3"
	_ "github.com/go-sql-driver/mysql"
)

// MySQL 配置
type ConfigModel struct {
	Uri string `yaml:"uri"`
}

// Connect 使用当前配置创建 MySQL 连接池，可注册到 goi.Database.Connect。
func (config *ConfigModel) Connect(engine string) *sql.DB {
	if config == nil {
		panic("MySQL 配置未初始化")
	}
	var err error
	mysqlDB, err := sql.Open(engine, config.Uri)
	if err != nil {
		goi.Log.Error(err)
		panic(err)
	}
	// 设置连接池参数
	mysqlDB.SetMaxOpenConns(10)           // 设置最大打开连接数
	mysqlDB.SetMaxIdleConns(5)            // 设置最大空闲连接数
	mysqlDB.SetConnMaxLifetime(time.Hour) // 设置连接的最大存活时间
	return mysqlDB
}

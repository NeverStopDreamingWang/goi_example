package sqlite3db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/NeverStopDreamingWang/goi/v3"
	_ "github.com/mattn/go-sqlite3"
)

// SQLite3 配置
type ConfigModel struct {
	Uri string `yaml:"uri"`
}

var SQLite3DB *sql.DB

// Connect 使用当前配置创建 SQLite3 连接池，可注册到 goi.Database.Connect。
func (config *ConfigModel) Connect(engine string) *sql.DB {
	if config == nil {
		panic("SQLite3 配置未初始化")
	}
	var err error
	DB_DIR := filepath.Join(goi.Settings.BaseDir, "db/")
	_, err = os.Stat(DB_DIR)
	if os.IsNotExist(err) {
		err = os.MkdirAll(DB_DIR, 0755)
		if err != nil {
			panic(fmt.Sprintf("创建数据库目录错误: %v", err))
		}
	}
	DataSourceName := filepath.Join(DB_DIR, config.Uri)
	SQLite3DB, err = sql.Open(engine, DataSourceName)
	if err != nil {
		goi.Log.Error(err)
		panic(err)
	}
	return SQLite3DB
}

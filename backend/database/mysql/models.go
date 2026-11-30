package mysql

import (
	"context"
	"time"

	"github.com/NeverStopDreamingWang/goi/v3"
	"github.com/NeverStopDreamingWang/goi/v3/db"
	"github.com/NeverStopDreamingWang/goi/v3/db/mysql"
)

func init() {
	if _, configured := goi.Settings.Databases["mysql"]; !configured {
		return
	}
	// MySQL 数据库
	mysqlDB := db.Connect[*mysql.Engine]("mysql")
	mysqlDB.Migrate(context.Background(), UserModel{})
}

type UserStatusType uint16

const (
	DISABLE UserStatusType = iota // 禁用
	NORMAL                        // 正常
)

// 用户表
type UserModel struct {
	Id            *int64          `field_name:"id" field_type:"BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT 'ID'" json:"id"`
	Username      *string         `field_name:"username" field_type:"VARCHAR(255) NOT NULL UNIQUE COMMENT '用户名'" json:"username"`
	Password      *string         `field_name:"password" field_type:"VARCHAR(255) NOT NULL COMMENT '密码'" json:"-"`
	Email         *string         `field_name:"email" field_type:"VARCHAR(255) NOT NULL UNIQUE COMMENT '邮箱'" json:"email"`
	Status        *UserStatusType `field_name:"status" field_type:"SMALLINT unsigned DEFAULT 1 COMMENT '状态'" json:"status"`
	LastLoginTime *time.Time      `field_name:"last_login_time" field_type:"DATETIME DEFAULT NULL COMMENT '最后登录时间'" json:"last_login_time"`
	CreateTime    *time.Time      `field_name:"create_time" field_type:"DATETIME NOT NULL COMMENT '创建时间'" json:"create_time"`
	UpdateTime    *time.Time      `field_name:"update_time" field_type:"DATETIME DEFAULT NULL COMMENT '更新时间'" json:"update_time"`
}

// 设置表配置
func (userModel UserModel) ModelSet() *mysql.Settings {
	encryptFields := []string{
		"username",
		"password",
	}

	modelSettings := &mysql.Settings{
		MigrationsHandler: mysql.MigrationsHandler{ // 迁移时处理函数
			BeforeHandler: nil,      // 迁移之前处理函数
			AfterHandler:  InitUser, // 迁移之后处理函数
		},

		Schema:          "test_goi",           // 设置数据库名称
		TableName:       "user_tb",            // 设置表名
		Engine:          "InnoDB",             // 设置存储引擎，默认: InnoDB
		AUTO_INCREMENT:  1,                    // 设置自增长起始值
		DEFAULT_CHARSET: "utf8mb4",            // 设置默认字符集，如: utf8mb4
		COLLATE:         "utf8mb4_0900_ai_ci", // 设置校对规则，如 utf8mb4_0900_ai_ci;
		MIN_ROWS:        0,                    // 设置最小行数
		MAX_ROWS:        0,                    // 设置最大行数
		CHECKSUM:        0,                    // 表格的校验和算法，如 1 开启校验和
		DELAY_KEY_WRITE: 0,                    // 控制非唯一索引的写延迟，如 1
		ROW_FORMAT:      "",                   // 设置行的存储格式，如 DYNAMIC, COMPACT, FULL.
		DATA_DIRECTORY:  "",                   // 设置数据存储目录
		INDEX_DIRECTORY: "",                   // 设置数据存储目录
		PARTITION_BY:    "",                   // 定义分区方式，如 RANGE、HASH、LIST
		COMMENT:         "用户表",                // 设置表注释

		// 自定义配置
		Settings: goi.Params{
			"encrypt_fields": encryptFields,
		},
	}

	return modelSettings
}

// 初始化数据
func InitUser() error {
	ctx := context.Background()
	initUserList := [][]any{
		{"admin", "admin", "admin@qq.com", UserStatusType(1)},
	}
	var err error

	mysqlDB := db.Connect[*mysql.Engine]("mysql")
	mysqlDB.SetModel(UserModel{})
	total, err := mysqlDB.Count(ctx)
	if err != nil {
		return err
	}
	if total > 0 {
		return nil
	}

	// 初始化数据

	for _, item := range initUserList {
		var (
			Username = item[0].(string)
			Password = item[1].(string)
			Email    = item[2].(string)
			Status   = item[3].(UserStatusType)
		)
		user := &UserModel{
			Username: &Username,
			Password: &Password,
			Email:    &Email,
			Status:   &Status,
		}
		// 参数验证
		err = user.Validate(ctx)
		if err != nil {
			return err
		}
		// 添加
		err = user.Create(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

package user

import (
	"context"
	"errors"

	"goi_example/backend/permission/role"
	"goi_example/backend/utils"

	"github.com/NeverStopDreamingWang/goi/v3"
	"github.com/NeverStopDreamingWang/goi/v3/auth"
	"github.com/NeverStopDreamingWang/goi/v3/db"
	"github.com/NeverStopDreamingWang/goi/v3/db/sqlite3"
)

func (self UserModel) Validate(ctx context.Context) error {
	sqlite3DB := db.Connect[*sqlite3.Engine]("default")
	return self.validate(ctx, sqlite3DB)
}

// validate 使用指定引擎验证用户，供业务入口和迁移钩子复用。
func (self UserModel) validate(ctx context.Context, sqlite3DB *sqlite3.Engine) error {
	sqlite3DB.SetModel(self)

	if self.Id != nil {
		sqlite3DB = sqlite3DB.Where("`id` != ?", self.Id)
	}

	if self.Username != nil {
		flag, err := sqlite3DB.Where("`username` = ?", self.Username).Exists(ctx)
		if err != nil {
			return errors.New("查询数据库错误")
		}
		if flag == true {
			return errors.New("用户名重复")
		}
	}
	if self.Email != nil {
		flag, err := sqlite3DB.Where("`email` = ?", self.Email).Exists(ctx)
		if err != nil {
			return errors.New("查询数据库错误")
		}
		if flag == true {
			return errors.New("邮箱已使用")
		}
	}
	if self.Status != nil {
		if *self.Status != DISABLE && *self.Status != NORMAL {
			return errors.New("用户状态错误")
		}
	}
	if self.RoleId != nil {
		// 验证角色是否存在
		sqlite3DB.SetModel(role.RoleModel{})
		flag, err := sqlite3DB.Where("`id` = ?", self.RoleId).Exists(ctx)
		if err != nil {
			return errors.New("查询数据库错误")
		}
		if flag == false {
			return errors.New("角色不存在")
		}
	}
	return nil
}

func (self *UserModel) Create(ctx context.Context) error {
	sqlite3DB := db.Connect[*sqlite3.Engine]("default")
	return self.create(ctx, sqlite3DB)
}

// create 保留密码加密和字段校验，并使用指定引擎写入用户。
func (self *UserModel) create(ctx context.Context, sqlite3DB *sqlite3.Engine) error {
	if self.CreateTime == nil {
		CreateTime := goi.GetTime()
		self.CreateTime = &CreateTime
	}

	// 密码加密
	encryptPassword, err := auth.MakePassword(*self.Password)
	if err != nil {
		return errors.New("密码格式错误")
	}
	self.Password = &encryptPassword

	err = sqlite3.Validate(self, true)
	if err != nil {
		return err
	}

	sqlite3DB.SetModel(self)
	result, err := sqlite3DB.Insert(ctx, self, true)
	if err != nil {
		return errors.New("添加用户错误")
	}
	id, err := result.LastInsertId()
	if err != nil {
		return errors.New("添加用户错误")
	}
	self.Id = &id
	return nil
}

func (self *UserModel) Update(ctx context.Context, validated_data *UserModel) error {
	if validated_data.Password != nil {
		// 密码加密
		encryptPassword, err := auth.MakePassword(*validated_data.Password)
		if err != nil {
			return errors.New("密码格式错误")
		}
		validated_data.Password = &encryptPassword
	}

	UpdateTime := goi.GetTime()
	validated_data.UpdateTime = &UpdateTime

	sqlite3DB := db.Connect[*sqlite3.Engine]("default")
	sqlite3DB.SetModel(self)

	_, err := sqlite3DB.Where("`id` = ?", self.Id).Update(ctx, validated_data, true)
	if err != nil {
		return errors.New("修改用户错误")
	}
	utils.Update(self, validated_data)
	return nil
}

func (self UserModel) Delete(ctx context.Context) error {
	sqlite3DB := db.Connect[*sqlite3.Engine]("default")
	sqlite3DB.SetModel(self)
	_, err := sqlite3DB.Where("`id` = ?", self.Id).Delete(ctx)
	if err != nil {
		return errors.New("删除用户错误")
	}
	return nil
}

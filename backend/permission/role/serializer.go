package role

import (
	"context"
	"database/sql"
	"errors"

	"goi_example/backend/utils"

	"github.com/NeverStopDreamingWang/goi/v3"
	"github.com/NeverStopDreamingWang/goi/v3/db"
	"github.com/NeverStopDreamingWang/goi/v3/db/sqlite3"
)

func (self RoleModel) Validate(ctx context.Context) error {
	sqlite3DB := db.Connect[*sqlite3.Engine]("default")
	return self.validate(ctx, sqlite3DB)
}

// validate 使用指定引擎验证角色，供业务入口和迁移钩子复用。
func (self RoleModel) validate(ctx context.Context, sqlite3DB *sqlite3.Engine) error {
	sqlite3DB.SetModel(self)

	if self.Id != nil {
		sqlite3DB = sqlite3DB.Where("`id` != ?", self.Id)
	}

	if self.Name != nil {
		flag, err := sqlite3DB.Where("`name` = ?", self.Name).Exists(ctx)
		if err != nil {
			return errors.New("查询数据库错误")
		}
		if flag == true {
			return errors.New("角色名重复")
		}
	}
	return nil
}

func (self *RoleModel) Create(ctx context.Context) error {
	sqlite3DB := db.Connect[*sqlite3.Engine]("default")
	return self.create(ctx, sqlite3DB)
}

// create 使用指定引擎创建角色及菜单关联，复用已有事务。
func (self *RoleModel) create(ctx context.Context, sqlite3DB *sqlite3.Engine) error {
	if self.CreateTime == nil {
		CreateTime := goi.GetTime()
		self.CreateTime = &CreateTime
	}

	err := sqlite3.Validate(self, true)
	if err != nil {
		return err
	}

	err = sqlite3DB.WithTransaction(ctx, func(engine *sqlite3.Engine, args ...any) error {
		engine.SetModel(self)
		result, err := engine.Insert(ctx, self, true)
		if err != nil {
			return errors.New("添加角色错误")
		}
		id, err := result.LastInsertId()
		if err != nil {
			return errors.New("添加角色错误")
		}
		self.Id = &id

		for _, menu_id := range self.MenuList {
			roleMenu := RoleMenuModel{
				RoleId: self.Id,
				MenuId: menu_id,
			}
			err = roleMenu.Create(ctx, engine)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

func (self *RoleModel) Update(ctx context.Context, validated_data *RoleModel) error {
	UpdateTime := goi.GetTime()
	validated_data.UpdateTime = &UpdateTime

	sqlite3DB := db.Connect[*sqlite3.Engine]("default")
	err := sqlite3DB.WithTransaction(ctx, func(engine *sqlite3.Engine, args ...any) error {
		engine.SetModel(self)
		_, err := engine.Where("`id` = ?", self.Id).Update(ctx, validated_data, true)
		if err != nil {
			return errors.New("修改角色错误")
		}

		if validated_data.MenuList == nil {
			return nil
		}

		engine.SetModel(RoleMenuModel{})
		_, err = engine.Where("`role_id` = ?", self.Id).Delete(ctx)
		if err != nil {
			return errors.New("修改角色错误")
		}
		for _, menu_id := range validated_data.MenuList {
			roleMenu := RoleMenuModel{
				RoleId: self.Id,
				MenuId: menu_id,
			}
			err = roleMenu.Create(ctx, engine)
			if err != nil {
				return err
			}
		}
		return nil
	})
	utils.Update(self, validated_data)
	return err
}

func (self RoleModel) Delete(ctx context.Context) error {
	sqlite3DB := db.Connect[*sqlite3.Engine]("default")

	err := sqlite3DB.WithTransaction(ctx, func(engine *sqlite3.Engine, args ...any) error {
		engine.SetModel(self)
		_, err := engine.Where("`id` = ?", self.Id).Delete(ctx)
		if err != nil {
			return err
		}

		engine.SetModel(RoleMenuModel{})
		_, err = engine.Where("`role_id` = ?", self.Id).Delete(ctx)
		if err != nil {
			return errors.New("删除角色错误")
		}
		return nil
	})
	return err
}

func (self *RoleMenuModel) Create(ctx context.Context, engine *sqlite3.Engine) error {
	err := sqlite3.Validate(self, true)
	if err != nil {
		return err
	}
	// 关联角色权限
	engine.SetModel(self)
	flag, err := engine.Where("`role_id`=? and `menu_id`=?", self.RoleId, self.MenuId).Exists(ctx)
	if err != nil && errors.Is(err, sql.ErrNoRows) == false {
		return errors.New("添加角色菜单错误")
	}
	if flag == true {
		return nil
	}
	engine.SetModel(self)
	_, err = engine.Insert(ctx, self, true)
	if err != nil {
		return errors.New("添加角色菜单错误")
	}
	return nil
}

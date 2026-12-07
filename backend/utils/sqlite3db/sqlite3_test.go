package sqlite3db

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/NeverStopDreamingWang/goi/v3"
	"github.com/NeverStopDreamingWang/goi/v3/db"
	"github.com/NeverStopDreamingWang/goi/v3/db/sqlite3"
)

type ormCompatibilityModel struct {
	ID     *int64  `field_name:"id" field_type:"INTEGER PRIMARY KEY AUTOINCREMENT"`
	Name   *string `field_name:"name" field_type:"TEXT NOT NULL"`
	Note   *string `field_name:"note" field_type:"TEXT"`
	before func(context.Context, *sqlite3.Engine) error
	after  func(context.Context, *sqlite3.Engine) error
}

func (ormCompatibilityModel) ModelSet() *sqlite3.Settings {
	return &sqlite3.Settings{TableName: "orm_compatibility"}
}

func (model ormCompatibilityModel) BeforeMigrate(ctx context.Context, engine *sqlite3.Engine) error {
	if model.before != nil {
		return model.before(ctx, engine)
	}
	return nil
}

func (model ormCompatibilityModel) AfterMigrate(ctx context.Context, engine *sqlite3.Engine) error {
	if model.after != nil {
		return model.after(ctx, engine)
	}
	return nil
}

// TestConnectGoiV3ORM 只使用临时 SQLite 文件，不加载项目配置或应用初始化逻辑。
func TestConnectGoiV3ORM(t *testing.T) {
	server := goi.NewHTTPServer()
	oldDB := SQLite3DB
	oldBaseDir, oldDebug, oldLog := server.Settings.BaseDir, server.Settings.Debug, goi.Log
	root := t.TempDir()
	var database *goi.Database
	var logger *goi.Logger
	t.Cleanup(func() {
		if database != nil {
			if err := database.Close(); err != nil {
				t.Errorf("close temporary database: %v", err)
			}
		}
		if logger != nil {
			if err := logger.Close(); err != nil {
				t.Errorf("close temporary logger: %v", err)
			}
		}
		SQLite3DB = oldDB
		server.Settings.BaseDir, server.Settings.Debug, goi.Log = oldBaseDir, oldDebug, oldLog
	})

	server.Settings.BaseDir = root
	server.Settings.Debug = false
	logger = goi.NewLogger(filepath.Join(root, "orm.log"))
	goi.Log = logger
	config := &ConfigModel{Uri: "v3-compatibility.sqlite3"}
	database = &goi.Database{Engine: "sqlite3", Connect: config.Connect}
	engine := db.ConnectDatabase[*sqlite3.Engine]("orm-compatibility", database)
	ctx := context.Background()
	if err := engine.DB.PingContext(ctx); err != nil {
		t.Fatalf("open temporary SQLite database (requires CGO and a C compiler): %v", err)
	}
	if engine.DB != SQLite3DB || engine.DB != database.DB() {
		t.Fatal("ORM did not reuse the connection created by Connect")
	}
	var one int
	if err := engine.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		t.Fatal(err)
	}
	originalSQL := engine.GetSQL()
	var migrationEngine *sqlite3.Engine
	beforeCalls, afterCalls := 0, 0
	migrationModel := ormCompatibilityModel{
		before: func(gotCtx context.Context, current *sqlite3.Engine) error {
			if gotCtx != ctx || current == engine || current.DB != engine.DB {
				return errors.New("before hook did not receive the migration context and local engine")
			}
			beforeCalls++
			migrationEngine = current
			return nil
		},
		after: func(gotCtx context.Context, current *sqlite3.Engine) error {
			if gotCtx != ctx || current != migrationEngine || beforeCalls != 1 {
				return errors.New("after hook did not share the migration engine or run after before")
			}
			afterCalls++
			name := "migration-seed"
			_, err := current.Fields("Name").Insert(gotCtx, ormCompatibilityModel{Name: &name}, true)
			return err
		},
	}
	engine.Migrate(ctx, migrationModel)
	engine.Migrate(ctx, migrationModel)
	if beforeCalls != 1 || afterCalls != 1 || engine.GetSQL() != originalSQL {
		t.Fatalf("migration changed caller SQL or repeated hooks: before=%d, after=%d, SQL=%q", beforeCalls, afterCalls, engine.GetSQL())
	}
	seedResult, err := engine.SetModel(ormCompatibilityModel{}).Where("name = ?", "migration-seed").Delete(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if affected, err := seedResult.RowsAffected(); err != nil || affected != 1 {
		t.Fatalf("migration hook did not seed the new table: affected=%d, err=%v", affected, err)
	}

	name, note := "before", "keep"
	result, err := engine.SetModel(ormCompatibilityModel{}).Insert(ctx, ormCompatibilityModel{Name: &name, Note: &note}, true)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil || id <= 0 {
		t.Fatalf("insert ID=%d, error=%v", id, err)
	}
	readRecord := func() ormCompatibilityModel {
		t.Helper()
		var record ormCompatibilityModel
		if err := engine.SetModel(ormCompatibilityModel{}).Where("id = ?", id).First(ctx, &record); err != nil {
			t.Fatal(err)
		}
		return record
	}

	updatedName := "after"
	_, err = engine.SetModel(ormCompatibilityModel{}).Fields("Name", "Note").Where("id = ?", id).
		Update(ctx, ormCompatibilityModel{Name: &updatedName}, true)
	if err != nil {
		t.Fatal(err)
	}
	got := readRecord()
	if got.Name == nil || *got.Name != updatedName || got.Note == nil || *got.Note != note {
		t.Fatalf("skipNil=true did not preserve Note: %+v", got)
	}
	_, err = engine.SetModel(ormCompatibilityModel{}).Fields("Note").Where("id = ?", id).
		Update(ctx, ormCompatibilityModel{}, false)
	if err != nil {
		t.Fatal(err)
	}
	got = readRecord()
	if got.Name == nil || *got.Name != updatedName || got.Note != nil {
		t.Fatalf("selected nil field was not written as NULL: %+v", got)
	}

	var records []ormCompatibilityModel
	if err := engine.SetModel(ormCompatibilityModel{}).Select(ctx, &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].ID == nil || *records[0].ID != id {
		t.Fatalf("unexpected slice result: %+v", records)
	}
	assertMap := func(row map[string]any) {
		t.Helper()
		if len(row) != 3 {
			t.Fatalf("unexpected map fields: %#v", row)
		}
		for _, key := range []string{"ID", "Name", "Note"} {
			if _, ok := row[key]; !ok {
				t.Fatalf("map must use Go field name %q: %#v", key, row)
			}
		}
		if value, ok := row["Name"].(*string); !ok || value == nil || *value != updatedName {
			t.Fatalf("unexpected map Name: %#v", row["Name"])
		}
		if value, ok := row["Note"].(*string); !ok || value != nil {
			t.Fatalf("unexpected nullable map Note: %#v", row["Note"])
		}
	}
	row := make(map[string]any)
	if err := engine.SetModel(ormCompatibilityModel{}).Where("id = ?", id).First(ctx, row); err != nil {
		t.Fatal(err)
	}
	assertMap(row)
	var rows []map[string]any
	if err := engine.SetModel(ormCompatibilityModel{}).Select(ctx, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("unexpected map slice length: %d", len(rows))
	}
	assertMap(rows[0])

	rollback := errors.New("rollback compatibility test")
	err = engine.SetModel(ormCompatibilityModel{}).WithTransaction(ctx, func(tx *sqlite3.Engine, _ ...any) error {
		transactionName := "rolled-back"
		if _, err := tx.Fields("Name").Insert(ctx, ormCompatibilityModel{Name: &transactionName}, true); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("transaction error=%v, want rollback sentinel", err)
	}
	count, err := engine.SetModel(ormCompatibilityModel{}).Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("transaction did not roll back: count=%d, error=%v", count, err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := engine.SetModel(ormCompatibilityModel{}).Count(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled count error=%v", err)
	}
	if _, err := engine.SetModel(ormCompatibilityModel{}).Fields("Name").Where("id = ?", id).
		Update(canceled, ormCompatibilityModel{Name: &name}, true); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled update error=%v", err)
	}

	// 基础 SQL 入口也应展开集合，并将展开后的参数交给真实 SQLite 驱动。
	var matched int64
	err = engine.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM orm_compatibility WHERE id IN ? AND id NOT IN ? AND name = ?",
		[]int64{id}, [1]int64{-1}, updatedName).Scan(&matched)
	if err != nil || matched != 1 {
		t.Fatalf("QueryRowContext IN expansion: count=%d, error=%v", matched, err)
	}
	queryRows, err := engine.QueryContext(ctx,
		"SELECT id FROM orm_compatibility WHERE id IN ? AND name = ?", []int64{id}, updatedName)
	if err != nil {
		t.Fatal(err)
	}
	defer queryRows.Close()
	var selectedID int64
	if !queryRows.Next() {
		t.Fatalf("QueryContext IN expansion returned no row: %v", queryRows.Err())
	}
	if err := queryRows.Scan(&selectedID); err != nil || selectedID != id {
		t.Fatalf("QueryContext IN expansion: id=%d, error=%v", selectedID, err)
	}
	if queryRows.Next() || queryRows.Err() != nil {
		t.Fatalf("QueryContext IN expansion returned unexpected rows: %v", queryRows.Err())
	}
	if err := queryRows.Close(); err != nil {
		t.Fatal(err)
	}

	// 在事务中验证写入与读取，并回滚，确认集合展开不会绕过当前事务。
	err = engine.WithTransaction(ctx, func(tx *sqlite3.Engine, _ ...any) error {
		result, err := tx.ExecuteContext(ctx,
			"UPDATE orm_compatibility SET name = ? WHERE id IN ?", "raw-transaction", [1]int64{id})
		if err != nil {
			return err
		}
		if affected, err := result.RowsAffected(); err != nil || affected != 1 {
			return errors.New("ExecuteContext IN expansion did not update one row")
		}
		var transactionName string
		if err := tx.QueryRowContext(ctx,
			"SELECT name FROM orm_compatibility WHERE id IN ?", []int64{id}).Scan(&transactionName); err != nil {
			return err
		}
		if transactionName != "raw-transaction" {
			return errors.New("raw SQL query did not use the current transaction")
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("raw SQL transaction error=%v, want rollback sentinel", err)
	}
	got = readRecord()
	if got.Name == nil || *got.Name != updatedName {
		t.Fatalf("raw SQL transaction did not roll back: %+v", got)
	}
}

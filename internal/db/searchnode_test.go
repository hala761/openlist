package db

import (
	"testing"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestDeleteNestedSearchNode(t *testing.T) {
	oldConf := conf.Conf
	defer func() { conf.Conf = oldConf }()
	conf.Conf = conf.DefaultConfig(t.TempDir())
	old := db
	defer func() { db = old }()
	conn, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db = conn
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err = db.AutoMigrate(&model.SearchNode{}); err != nil {
		t.Fatal(err)
	}
	nodes := []model.SearchNode{{Parent: "/资料", Name: "a_b", IsDir: true}, {Parent: "/资料/a_b/sub", Name: "file"}, {Parent: "/资料/axb/sub", Name: "keep"}}
	if err = BatchCreateSearchNodes(&nodes); err != nil {
		t.Fatal(err)
	}
	if err = DeleteSearchNodesByParent("/资料/a_b"); err != nil {
		t.Fatal(err)
	}
	var got []model.SearchNode
	if err = db.Find(&got).Error; err != nil || len(got) != 1 || got[0].Name != "keep" {
		t.Fatalf("%v %v", got, err)
	}
}

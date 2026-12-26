package bleve

import (
	"context"
	"testing"

	"github.com/OpenListTeam/OpenList/v4/internal/model"
)

func TestFilenameSearch(t *testing.T) {
	p := t.TempDir() + "/idx"
	idx, err := Init(&p)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	b := &Bleve{BIndex: idx}
	ctx := context.Background()
	nodes := []model.SearchNode{{Parent: "/书", Name: "中文报告.PDF", Size: 123}, {Parent: "/书/子", Name: "中文资料", IsDir: true}, {Parent: "/书架", Name: "中文报告.PDF"}}
	if err = b.Index(ctx, nodes[0]); err != nil {
		t.Fatal(err)
	}
	if err = b.BatchIndex(ctx, nodes[1:]); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		k    string
		s, n int
	}{{"中文", 0, 2}, {"中文报告.PDF", 0, 1}, {"中文 .pdf", 2, 1}, {"中文", 1, 1}, {"中文", 2, 1}, {"中文.*", 0, 0}} {
		req := model.SearchReq{Parent: "/书", Keywords: c.k, Scope: c.s}
		req.Page = 1
		req.PerPage = 10
		got, total, err := b.Search(ctx, req)
		if err != nil || len(got) != c.n || int(total) != c.n {
			t.Errorf("%+v: got %v, total %d, err %v", c, got, total, err)
		}
	}
}

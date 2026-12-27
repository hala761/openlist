package search

import (
	"context"
	"fmt"
	"sync"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/errs"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/internal/search/searcher"
	log "github.com/sirupsen/logrus"
)

// Serialise destructive operations. Searches may continue during traversal,
// but must not use an engine while it is being cleared or released.
var (
	maintenance sync.Mutex
	engineMu    sync.RWMutex
	instance    searcher.Searcher
)

func Init(mode string) error {
	if !maintenance.TryLock() {
		return errs.BuildIndexIsRunning
	}
	defer maintenance.Unlock()
	engineMu.RLock()
	same := instance != nil && instance.Config().Name == mode
	engineMu.RUnlock()
	if same {
		return nil
	}
	var next searcher.Searcher
	if mode != "none" {
		create, ok := searcher.NewMap[mode]
		if !ok {
			return fmt.Errorf("unsupported index: %s", mode)
		}
		var err error
		next, err = create()
		if err != nil {
			return fmt.Errorf("initialize %s: %w", mode, err)
		}
	}
	engineMu.Lock()
	defer engineMu.Unlock()
	old := instance
	instance = next
	if old != nil {
		if err := old.Release(context.Background()); err != nil {
			log.Errorf("release previous search engine: %v", err)
		}
	}
	return nil
}

func Search(ctx context.Context, req model.SearchReq) ([]model.SearchNode, int64, error) {
	engineMu.RLock()
	defer engineMu.RUnlock()
	if instance == nil {
		return nil, 0, errs.SearchNotAvailable
	}
	return instance.Search(ctx, req)
}

const searchBatchSize = 1000

func SearchFiltered(ctx context.Context, req model.SearchReq, filter searcher.Filter) ([]model.SearchNode, int64, error) {
	engineMu.RLock()
	defer engineMu.RUnlock()
	if instance == nil {
		return nil, 0, errs.SearchNotAvailable
	}
	if filteredSearcher, ok := instance.(searcher.FilteredSearcher); ok {
		return filteredSearcher.SearchFiltered(ctx, req, filter)
	}

	batchReq := req
	batchReq.Page = 1
	batchReq.PerPage = searchBatchSize
	from := int64(req.Page-1) * int64(req.PerPage)
	to := from + int64(req.PerPage)
	var (
		result         []model.SearchNode
		filteredTotal  int64
		processedTotal int64
	)
	for {
		nodes, total, err := instance.Search(ctx, batchReq)
		if err != nil {
			return nil, 0, err
		}
		for _, node := range nodes {
			if filter != nil && !filter(node) {
				continue
			}
			if filteredTotal >= from && filteredTotal < to {
				result = append(result, node)
			}
			filteredTotal++
		}
		processedTotal += int64(len(nodes))
		if len(nodes) == 0 || processedTotal >= total {
			break
		}
		batchReq.Page++
	}
	return result, filteredTotal, nil
}

func Index(ctx context.Context, parent string, obj model.Obj) error {
	engineMu.RLock()
	defer engineMu.RUnlock()
	if instance == nil {
		return errs.SearchNotAvailable
	}
	return instance.Index(ctx, model.SearchNode{
		Parent: parent,
		Name:   obj.GetName(),
		IsDir:  obj.IsDir(),
		Size:   obj.GetSize(),
	})
}

type ObjWithParent struct {
	Parent string
	model.Obj
}

func BatchIndex(ctx context.Context, objs []ObjWithParent) error {
	engineMu.RLock()
	defer engineMu.RUnlock()
	if instance == nil {
		return errs.SearchNotAvailable
	}
	if len(objs) == 0 {
		return nil
	}
	return batchIndex(ctx, objs)
}

// Caller holds an engine read lock or owns maintenance.
func batchIndex(ctx context.Context, objs []ObjWithParent) error {
	var searchNodes []model.SearchNode
	for i := range objs {
		searchNodes = append(searchNodes, model.SearchNode{
			Parent: objs[i].Parent,
			Name:   objs[i].GetName(),
			IsDir:  objs[i].IsDir(),
			Size:   objs[i].GetSize(),
		})
	}
	return instance.BatchIndex(ctx, searchNodes)
}

func init() {
	op.RegisterSettingItemHook(conf.SearchIndex, func(item *model.SettingItem) error {
		log.Debugf("searcher init, mode: %s", item.Value)
		return Init(item.Value)
	})
}

package search

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/errs"
	"github.com/OpenListTeam/OpenList/v4/internal/fs"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/internal/setting"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
	mapset "github.com/deckarep/golang-set/v2"
	log "github.com/sirupsen/logrus"
)

type indexJob struct {
	cancel   context.CancelFunc
	progress atomic.Pointer[model.IndexProgress]
}

var current atomic.Pointer[indexJob]

func Running() bool { return current.Load() != nil }

func Stop() bool {
	job := current.Load()
	if job == nil {
		return false
	}
	job.cancel()
	return true
}

// Reserve the job before responding to the API, including the clear phase.
func StartIndex(paths []string, depth int, rebuild bool) error {
	if !maintenance.TryLock() {
		return errs.BuildIndexIsRunning
	}
	if instance == nil {
		maintenance.Unlock()
		return errs.SearchNotAvailable
	}
	if !rebuild && !instance.Config().AutoUpdate {
		maintenance.Unlock()
		return errs.NotSupport
	}
	var roots []string
	for _, p := range paths {
		if strings.TrimSpace(p) != "" {
			roots = append(roots, utils.FixAndCleanPath(strings.TrimSuffix(p, "\r")))
		}
	}
	if len(roots) == 0 {
		maintenance.Unlock()
		return fmt.Errorf("no index paths supplied")
	}
	ctx, cancel := context.WithCancel(context.Background())
	var previousCount uint64
	if !rebuild {
		if progress, err := Progress(); err == nil {
			previousCount = progress.ObjCount
		}
	}
	job := &indexJob{cancel: cancel}
	job.progress.Store(&model.IndexProgress{})
	current.Store(job)
	go func() {
		defer maintenance.Unlock()
		defer current.Store(nil)
		defer cancel()
		result := model.IndexProgress{}
		defer func() {
			if r := recover(); r != nil {
				result.Error = fmt.Sprintf("index failed: %v", r)
			}
			if ctx.Err() == context.Canceled {
				result.Error = "Indexing stopped by user"
			}
			if result.Error != "" {
				log.Errorf("index: %s", result.Error)
			}
			now := time.Now()
			if !rebuild {
				result.ObjCount = previousCount
			}
			result.IsDone = true
			result.LastDoneTime = &now
			WriteProgress(&result)
		}()
		WriteProgress(&result)
		if err := job.run(ctx, roots, depth, rebuild, &result); err != nil {
			result.Error = err.Error()
		}
	}()
	return nil
}

func clearEngine(ctx context.Context) error {
	engineMu.Lock()
	defer engineMu.Unlock()
	if instance == nil {
		return errs.SearchNotAvailable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return instance.Clear(ctx)
}

func Clear(ctx context.Context) error {
	if !maintenance.TryLock() {
		return errs.BuildIndexIsRunning
	}
	defer maintenance.Unlock()
	if err := clearEngine(ctx); err != nil {
		return err
	}
	WriteProgress(&model.IndexProgress{IsDone: true})
	return nil
}

func (job *indexJob) run(ctx context.Context, paths []string, depth int, rebuild bool, result *model.IndexProgress) error {
	admin, err := op.GetAdmin()
	if err != nil {
		return err
	}
	ctx = context.WithValue(ctx, conf.UserKey, admin)
	if rebuild {
		if err := clearEngine(ctx); err != nil {
			return fmt.Errorf("clear index: %w", err)
		}
	}
	// Keep memory bounded even when a large directory is returned all at once.
	batch := make([]ObjWithParent, 0, 1000)
	lastFlush := time.Now()
	flush := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		if err := batchIndex(ctx, batch); err != nil {
			return fmt.Errorf("index batch under %s: %w", batch[0].Parent, err)
		}
		result.ObjCount += uint64(len(batch))
		job.progress.Store(&model.IndexProgress{ObjCount: result.ObjCount})
		clear(batch)
		batch = batch[:0]
		lastFlush = time.Now()
		return nil
	}
	var firstErr error
	onError := func(err error) {
		if firstErr == nil {
			firstErr = err
		}
		log.Warnf("index: %v", err)
	}
	walk := func(p string, info model.Obj) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if isIgnorePath(p) {
			return filepath.SkipDir
		}
		if storage, _, err := op.GetStorageAndActualPath(p); err == nil && storage.GetStorage().DisableIndex {
			return filepath.SkipDir
		}
		if p != "/" {
			batch = append(batch, ObjWithParent{Parent: path.Dir(p), Obj: info})
		}
		if len(batch) == cap(batch) || time.Since(lastFlush) >= 5*time.Second {
			return flush()
		}
		return nil
	}
	for _, p := range paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		readCtx, cancel := context.WithTimeout(ctx, fs.WalkReadTimeout)
		info, err := fs.Get(readCtx, p, &fs.GetArgs{})
		cancel()
		if err != nil {
			onError(fmt.Errorf("get %s: %w", p, err))
			continue
		}
		if !rebuild {
			delCtx, cancel := context.WithTimeout(ctx, fs.WalkReadTimeout)
			err = instance.Del(delCtx, p)
			cancel()
			if err != nil {
				return fmt.Errorf("delete index for %s: %w", p, err)
			}
		}
		if err := fs.WalkFS(ctx, depth, p, info, walk, onError); err != nil {
			return err
		}
	}
	if err := flush(); err != nil {
		return err
	}
	return firstErr
}

func Update(ctx context.Context, parent string, objs []model.Obj) {
	if Running() || !engineMu.TryRLock() {
		return
	}
	defer engineMu.RUnlock()
	if instance == nil || !instance.Config().AutoUpdate || !setting.GetBool(conf.AutoUpdateIndex) || Running() {
		return
	}
	if isIgnorePath(parent) {
		return
	}
	// only update when index have built
	progress, err := Progress()
	if err != nil {
		log.Errorf("update search index error while get progress: %+v", err)
		return
	}
	if !progress.IsDone {
		return
	}

	// Use task queue for Meilisearch to avoid race conditions with async indexing
	if msInstance, ok := instance.(interface {
		EnqueueUpdate(parent string, objs []model.Obj)
	}); ok {
		// Enqueue task for async processing (diff calculation happens at consumption time)
		msInstance.EnqueueUpdate(parent, objs)
		return
	}

	unlock := lockUpdate(parent)
	defer unlock()

	nodes, err := instance.Get(ctx, parent)
	if err != nil {
		log.Errorf("update search index error while get nodes: %+v", err)
		return
	}
	now := mapset.NewSet[string]()
	for i := range objs {
		now.Add(objs[i].GetName())
	}
	old := mapset.NewSet[string]()
	for i := range nodes {
		old.Add(nodes[i].Name)
	}
	// delete data that no longer exists
	toDelete := old.Difference(now)
	toAdd := now.Difference(old)
	for i := range nodes {
		if toDelete.Contains(nodes[i].Name) && !op.HasStorage(path.Join(parent, nodes[i].Name)) {
			log.Debugf("delete index: %s", path.Join(parent, nodes[i].Name))
			err = instance.Del(ctx, path.Join(parent, nodes[i].Name))
			if err != nil {
				log.Errorf("update search index error while del old node: %+v", err)
				return
			}
		}
	}
	// collect files and folders to add in batch
	var toAddObjs []ObjWithParent
	for i := range objs {
		if toAdd.Contains(objs[i].GetName()) {
			log.Debugf("add index: %s", path.Join(parent, objs[i].GetName()))
			toAddObjs = append(toAddObjs, ObjWithParent{
				Parent: parent,
				Obj:    objs[i],
			})
		}
	}
	// batch index all files and folders at once
	if len(toAddObjs) > 0 {
		err = batchIndex(ctx, toAddObjs)
		if err != nil {
			log.Errorf("update search index error while batch index new nodes: %+v", err)
			return
		}
	}
}

func init() {
	op.RegisterObjsUpdateHook(Update)
}

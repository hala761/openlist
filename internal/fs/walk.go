package fs

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
)

const WalkReadTimeout = 2 * time.Minute

// WalkFS traverses filesystem fs starting at name up to depth levels.
//
// WalkFS will stop when current depth > `depth`. For each visited node,
// WalkFS calls walkFn. If a visited file system node is a directory and
// walkFn returns filepath.SkipDir, walkFS will skip traversal of this node.
func WalkFS(ctx context.Context, depth int, name string, info model.Obj, walkFn func(reqPath string, info model.Obj) error, onError func(error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	walkFnErr := walkFn(name, info)
	if walkFnErr != nil {
		if walkFnErr == filepath.SkipDir {
			return nil
		}
		return walkFnErr
	}
	if !info.IsDir() || depth == 0 {
		return nil
	}
	meta, _ := op.GetNearestMeta(name)
	readCtx, cancel := context.WithTimeout(context.WithValue(ctx, conf.MetaKey, meta), WalkReadTimeout)
	objs, err := List(readCtx, name, &ListArgs{})
	cancel()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		onError(fmt.Errorf("list %s: %w", name, err))
		return nil
	}
	for _, child := range objs {
		if err := WalkFS(ctx, depth-1, path.Join(name, child.GetName()), child, walkFn, onError); err != nil {
			return err
		}
	}
	return nil
}

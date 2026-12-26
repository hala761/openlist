package meilisearch

import (
	"context"
	"errors"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/search/searcher"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
	"github.com/meilisearch/meilisearch-go"
)

var config = searcher.Config{
	Name:       "meilisearch",
	AutoUpdate: true,
}

func init() {
	searcher.RegisterSearcher(config, func() (searcher.Searcher, error) {
		indexUid := conf.Conf.Meilisearch.Index
		if len(indexUid) == 0 {
			return nil, errors.New("index is blank")
		}
		m := Meilisearch{
			Client: meilisearch.New(
				conf.Conf.Meilisearch.Host,
				meilisearch.WithAPIKey(conf.Conf.Meilisearch.APIKey),
			),
			IndexUid: indexUid,
			FilterableAttributes: []string{"parent", "is_dir", "name",
				"parent_hash", "parent_path_hashes"},
			SearchableAttributes: []string{"name"},
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := m.Client.GetIndexWithContext(ctx, m.IndexUid)
		if err != nil {
			var mErr *meilisearch.Error
			ok := errors.As(err, &mErr)
			if ok && mErr.MeilisearchApiError.Code == "index_not_found" {
				task, err := m.Client.CreateIndexWithContext(ctx, &meilisearch.IndexConfig{
					Uid:        m.IndexUid,
					PrimaryKey: "id",
				})
				if err != nil {
					return nil, err
				}
				if err := m.wait(ctx, task.TaskUID); err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
		attributes, err := m.Client.Index(m.IndexUid).GetFilterableAttributesWithContext(ctx)
		if err != nil {
			return nil, err
		}
		if attributes == nil || !utils.SliceAllContains(*attributes, m.FilterableAttributes...) {
			task, err := m.Client.Index(m.IndexUid).UpdateFilterableAttributesWithContext(ctx, &m.FilterableAttributes)
			if err == nil {
				err = m.wait(ctx, task.TaskUID)
			}
			if err != nil {
				return nil, err
			}
		}

		attributes, err = m.Client.Index(m.IndexUid).GetSearchableAttributesWithContext(ctx)
		if err != nil {
			return nil, err
		}
		if attributes == nil || !utils.SliceAllContains(*attributes, m.SearchableAttributes...) {
			task, err := m.Client.Index(m.IndexUid).UpdateSearchableAttributesWithContext(ctx, &m.SearchableAttributes)
			if err == nil {
				err = m.wait(ctx, task.TaskUID)
			}
			if err != nil {
				return nil, err
			}
		}

		// Respect the server's pagination limit instead of submitting a platform-sized MaxInt.
		m.taskQueue = NewTaskQueueManager(&m)
		m.taskQueue.Start()

		return &m, nil
	})
}

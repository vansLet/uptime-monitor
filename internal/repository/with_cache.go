package repository

import (
	"context"
	"sync"
)

type RepositoryWithCache struct {
	mtx   *sync.Mutex
	cache map[int64]ModelUrl

	db RespositoryUrl
}

func (rc *RepositoryWithCache) RepositoryUrl() RespositoryUrl {
	return rc
}

func (rc *RepositoryWithCache) AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error) {
	result, err := rc.db.AddUrl(ctx, new)
	if err != nil {
		return new, err
	}
	rc.mtx.Lock()
	rc.cache[result.ID] = result
	rc.mtx.Unlock()

	return result, nil
}

func (rc *RepositoryWithCache) DeleteUrl(ctx context.Context, id int64) (old ModelUrl, err error) {
	old, err = rc.db.DeleteUrl(ctx, id)
	if err != nil {
		return old, err
	}
	rc.mtx.Lock()
	delete(rc.cache, old.ID)
	rc.mtx.Unlock()

	return
}

func (rc *RepositoryWithCache) getFromCache() ([]ModelUrl, bool) {
	rc.mtx.Lock()
	defer rc.mtx.Unlock()
	data := make([]ModelUrl, 0, 10)
	for _, value := range rc.cache {
		if value.ID < 1 {
			continue
		}
		data = append(data, value)
	}
	if len(data) == 0 {
		return data, false
	}
	return data, true

}

func (rc *RepositoryWithCache) GetAll(ctx context.Context) []ModelUrl {
	models, exists := rc.getFromCache()
	if exists {
		return models
	}

	models = rc.db.GetAll(ctx)
	rc.mtx.Lock()
	defer rc.mtx.Unlock()
	for _, v := range models {
		if v.ID < 1 {
			continue
		}
		rc.cache[v.ID] = v
	}
	return models
}

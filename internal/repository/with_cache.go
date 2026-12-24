package repository

import (
	"context"
	"sync"
)

type RepositoryWithCache struct {
	mtx        *sync.RWMutex
	cache      map[int64]ModelUrl
	counterVer int64

	db RepositoryUrl
}

func NewCacheUrl(ctx context.Context, db RepositoryUrl) (*RepositoryWithCache, error) {
	d, err := db.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	maps := make(map[int64]ModelUrl, len(d))
	for _, v := range d {
		maps[v.ID] = v
	}

	return &RepositoryWithCache{mtx: &sync.RWMutex{}, db: db, cache: maps, counterVer: 0}, nil
}

func (rc *RepositoryWithCache) RepositoryUrl() RepositoryUrl {
	return rc
}

func (rc *RepositoryWithCache) AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error) {
	result, err := rc.db.AddUrl(ctx, new)
	if err != nil {
		return new, err
	}
	rc.mtx.Lock()
	rc.cache[result.ID] = result
	rc.counterVer++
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
	rc.counterVer++
	rc.mtx.Unlock()
	return
}

func (rc *RepositoryWithCache) getFromCache() ([]ModelUrl, bool) {
	rc.mtx.RLock()
	defer rc.mtx.RUnlock()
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

func (rc *RepositoryWithCache) getVersionCounter() int64 {
	rc.mtx.RLock()
	defer rc.mtx.RUnlock()
	return rc.counterVer
}

func (rc *RepositoryWithCache) GetAll(ctx context.Context) ([]ModelUrl, error) {
	snapshotVver := rc.getVersionCounter()
	models, exists := rc.getFromCache()
	if exists {
		rc.mtx.Lock()
		sameVer := (snapshotVver == rc.counterVer)
		rc.mtx.Unlock()
		if sameVer {
			return models, nil
		}
	}
	models, err := rc.db.GetAll(ctx)
	if err != nil {
		return models, err
	}
	if len(models) == 0 {
		return models, nil
	}
	rc.mtx.Lock()
	defer rc.mtx.Unlock()
	for _, v := range models {
		if v.ID < 1 {
			continue
		}
		rc.cache[v.ID] = v
	}
	return models, nil
}

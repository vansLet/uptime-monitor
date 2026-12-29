package repository

import (
	"context"
	"sync"
)

type RepositoryWithCache struct {
	mtx         *sync.RWMutex
	cache       map[int64]ModelUrl
	ctxShutdown context.Context

	db RepositoryUrl
}

func NewCacheUrl(ctx context.Context, db RepositoryUrl) (*RepositoryWithCache, error) {
	d, err := db.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	maps := make(map[int64]ModelUrl, len(d))
	for _, v := range d {
		if v.ID < 1 {
			continue
		}
		maps[v.ID] = v
	}
	return &RepositoryWithCache{ctxShutdown: ctx, mtx: &sync.RWMutex{}, db: db, cache: maps}, nil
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
func (rc *RepositoryWithCache) getUrl(id int64) (ModelUrl, error) {
	rc.mtx.RLock()
	defer rc.mtx.RUnlock()
	v, ok := rc.cache[id]
	if !ok {
		return v, ErrUrlNotFound
	}
	return v, nil
}

func (rc *RepositoryWithCache) getFromCache() []ModelUrl {
	rc.mtx.RLock()
	defer rc.mtx.RUnlock()
	data := make([]ModelUrl, 0, len(rc.cache))
	for _, value := range rc.cache {
		if value.ID < 1 {
			continue
		}
		data = append(data, value)
	}
	return data
}

func (rc *RepositoryWithCache) GetByID(ctx context.Context, id int64) (ModelUrl, error) {

	select {
	case <-ctx.Done():
		return ModelUrl{}, ctx.Err()
	case <-rc.ctxShutdown.Done():
		return ModelUrl{}, rc.ctxShutdown.Err()
	default:
		return rc.getUrl(id)
	}
}

func (rc *RepositoryWithCache) GetAll(ctx context.Context) ([]ModelUrl, error) {
	select {
	case <-ctx.Done():
		return []ModelUrl{}, ctx.Err()
	case <-rc.ctxShutdown.Done():
		return []ModelUrl{}, rc.ctxShutdown.Err()
	default:
		return rc.getFromCache(), nil
	}
}

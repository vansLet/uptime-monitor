package repository

import "context"

type RespositoryUrl interface {
	AddUrl(ctx context.Context, new ModelUrl) (ModelUrl, error)

	DeleteUrl(ctx context.Context, id int) error

	GetById(ctx context.Context, id int) (ModelUrl, error)

	GetAll(ctx context.Context) []ModelUrl
}

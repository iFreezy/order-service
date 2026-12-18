package cgrpc

import (
	"context"

	ccatalog "github.com/iFreezy/order-service/internal/app/client/catalog"
	"github.com/iFreezy/order-service/internal/app/entity"
	catalogv1 "github.com/iFreezy/order-service/internal/pkg/grpc/gen/catalog/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type client struct {
	raw catalogv1.CatalogServiceClient
}

var _ ccatalog.Client = (*client)(nil)

var grpcCodeToAppError = map[codes.Code]error{
	codes.NotFound:        entity.ErrNotFound,
	codes.InvalidArgument: entity.ErrIncorrectParameters,
	codes.AlreadyExists:   entity.ErrAlreadyExists,
}

func NewClient(address string) (ccatalog.Client, *grpc.ClientConn, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return &client{raw: catalogv1.NewCatalogServiceClient(conn)}, conn, nil
}

func (c *client) Ping(ctx context.Context) error {
	_, err := c.raw.GetProducts(ctx, &catalogv1.GetProductsRequest{})
	return err
}

func (c *client) GetProduct(ctx context.Context, req *catalogv1.GetProductRequest) (*catalogv1.GetProductResponse, error) {
	response, err := c.raw.GetProduct(ctx, req)
	if err != nil {
		return nil, normalizeError(err)
	}
	return response, nil
}

func (c *client) GetProducts(ctx context.Context, req *catalogv1.GetProductsRequest) (*catalogv1.GetProductsResponse, error) {
	response, err := c.raw.GetProducts(ctx, req)
	if err != nil {
		return nil, normalizeError(err)
	}
	return response, nil
}

func normalizeError(err error) error {
	if rpcStatus, ok := status.FromError(err); ok {
		if appErr, found := grpcCodeToAppError[rpcStatus.Code()]; found {
			return appErr
		}
	}
	return entity.ErrInternal
}

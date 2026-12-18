package sorder

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/gofrs/uuid"
	ccatalog "github.com/iFreezy/order-service/internal/app/client/catalog"
	"github.com/iFreezy/order-service/internal/app/entity"
	"github.com/iFreezy/order-service/internal/app/repository"
	catalogv1 "github.com/iFreezy/order-service/internal/pkg/grpc/gen/catalog/v1"
)

type recordingRepo struct {
	repository.Order
	created *entity.Order
}

func (r *recordingRepo) Create(_ context.Context, order entity.Order) error {
	r.created = &order
	return nil
}

type catalogStub struct {
	ccatalog.Client
	request  *catalogv1.GetProductsRequest
	response *catalogv1.GetProductsResponse
	err      error
}

func (c *catalogStub) GetProducts(_ context.Context, req *catalogv1.GetProductsRequest) (*catalogv1.GetProductsResponse, error) {
	c.request = req
	return c.response, c.err
}

func TestCreate(t *testing.T) {
	r := &recordingRepo{}
	req := entity.RequestOrderCreate{Currency: "USD", Items: []entity.RequestOrderItemCreate{
		{ProductGUID: uuid.Must(uuid.NewV4()), Quantity: 2},
		{ProductGUID: uuid.Must(uuid.NewV4()), Quantity: 1},
	}}
	guids := []string{req.Items[0].ProductGUID.String(), req.Items[1].ProductGUID.String()}
	products := []*catalogv1.Product{{Guid: guids[1], Price: 3000}, {Guid: guids[0], Price: 1500}}
	catalog := &catalogStub{response: &catalogv1.GetProductsResponse{Products: products}}
	srv := NewService(r, catalog)
	order, err := srv.Create(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if order.TotalPrice != 6000 || order.Status != "pending" || order.GUID == uuid.Nil || r.created == nil {
		t.Fatalf("unexpected order: %+v", order)
	}
	if !reflect.DeepEqual(catalog.request.GetGuids(), guids) || len(order.Items) != 2 ||
		order.Items[0].UnitPrice != 1500 || order.Items[1].UnitPrice != 3000 {
		t.Fatalf("unexpected catalog request or order prices: %v, %+v", catalog.request, order.Items)
	}
	for _, item := range order.Items {
		if item.GUID == uuid.Nil || item.OrderGUID != order.GUID || !item.CreatedAt.Equal(order.CreatedAt) || !item.UpdatedAt.Equal(order.UpdatedAt) {
			t.Fatalf("inconsistent item: %+v", item)
		}
	}
	for _, tc := range []struct {
		name     string
		products []*catalogv1.Product
		missing  []string
		rpcErr   error
		want     error
	}{
		{name: "partial result", products: products[:1], missing: guids[:1], want: entity.ErrIncorrectParameters},
		{name: "omitted product", products: products[:1], want: entity.ErrIncorrectParameters},
		{name: "overflow", products: []*catalogv1.Product{products[0], {Guid: guids[0], Price: math.MaxInt64}}, want: entity.ErrIncorrectParameters},
		{name: "catalog error", rpcErr: entity.ErrInternal, want: entity.ErrInternal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r.created = nil
			catalog.response = &catalogv1.GetProductsResponse{Products: tc.products, MissingGuids: tc.missing}
			catalog.err = tc.rpcErr
			if _, err := srv.Create(t.Context(), req); !errors.Is(err, tc.want) || r.created != nil {
				t.Fatalf("Create error = %v, want %v without persistence", err, tc.want)
			}
		})
	}
}

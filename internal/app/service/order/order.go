package sorder

import (
	"context"
	"math"
	"time"

	"github.com/gofrs/uuid"
	ccatalog "github.com/iFreezy/order-service/internal/app/client/catalog"
	"github.com/iFreezy/order-service/internal/app/entity"
	"github.com/iFreezy/order-service/internal/app/repository"
	"github.com/iFreezy/order-service/internal/app/service"
	catalogv1 "github.com/iFreezy/order-service/internal/pkg/grpc/gen/catalog/v1"
)

type srv struct {
	repoOrder   repository.Order
	catalogGrpc ccatalog.Client
}

func NewService(repo repository.Order, catalog ccatalog.Client) service.Order {
	return &srv{repoOrder: repo, catalogGrpc: catalog}
}

func (s *srv) Create(ctx context.Context, req entity.RequestOrderCreate) (entity.Order, error) {
	guids := make([]string, len(req.Items))
	for i, item := range req.Items {
		guids[i] = item.ProductGUID.String()
	}
	products, err := s.catalogGrpc.GetProducts(ctx, &catalogv1.GetProductsRequest{Guids: guids})
	if err != nil {
		return entity.Order{}, err
	}
	if len(products.GetMissingGuids()) > 0 {
		return entity.Order{}, entity.ErrIncorrectParameters
	}

	prices := make(map[string]int64, len(products.GetProducts()))
	for _, product := range products.GetProducts() {
		prices[product.GetGuid()] = product.GetPrice()
	}

	now := time.Now()
	guid, err := uuid.NewV4()
	if err != nil {
		return entity.Order{}, err
	}
	order := entity.Order{GUID: guid, UserGUID: req.UserGUID, Currency: req.Currency, Status: "pending", CreatedAt: now, UpdatedAt: now, Items: make([]entity.OrderItem, 0, len(req.Items))}
	for i, item := range req.Items {
		unitPrice, ok := prices[guids[i]]
		if !ok || item.Quantity <= 0 || item.Quantity > math.MaxInt32 || unitPrice <= 0 ||
			unitPrice > (math.MaxInt64-order.TotalPrice)/int64(item.Quantity) {
			return entity.Order{}, entity.ErrIncorrectParameters
		}
		itemGUID, genErr := uuid.NewV4()
		if genErr != nil {
			return entity.Order{}, genErr
		}
		order.TotalPrice += int64(item.Quantity) * unitPrice
		order.Items = append(order.Items, entity.OrderItem{GUID: itemGUID, OrderGUID: guid, ProductGUID: item.ProductGUID, Quantity: item.Quantity, UnitPrice: unitPrice, CreatedAt: now, UpdatedAt: now})
	}
	if err = s.repoOrder.Create(ctx, order); err != nil {
		return entity.Order{}, err
	}
	return order, nil
}
func (s *srv) GetByGUID(ctx context.Context, guid uuid.UUID) (entity.Order, error) {
	return s.repoOrder.GetByGUID(ctx, guid)
}
func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestOrderUpdate) (entity.Order, error) {
	var order entity.Order
	err := s.repoOrder.InsideTx(ctx, func(txCtx context.Context) error {
		var err error
		order, err = s.repoOrder.GetByGUID(txCtx, guid)
		if err != nil {
			return err
		}
		order.Status = req.Status
		order.UpdatedAt = time.Now()
		return s.repoOrder.Update(txCtx, order)
	})
	return order, err
}
func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	return s.repoOrder.InsideTx(ctx, func(txCtx context.Context) error {
		if _, err := s.repoOrder.GetByGUID(txCtx, guid); err != nil {
			return err
		}
		return s.repoOrder.Delete(txCtx, guid)
	})
}
func (s *srv) List(ctx context.Context, req entity.RequestOrderList) ([]entity.Order, error) {
	return s.repoOrder.List(ctx, req.Status, req.UserGUID)
}

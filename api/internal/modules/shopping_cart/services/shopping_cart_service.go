package services

import (
	"context"
	"oriental-systems/internal/apperrors"
	transactionhelper "oriental-systems/internal/helpers/transaction"
	shoppingcartrequest "oriental-systems/internal/http/request/shopping_cart"
	shoppingcartresponse "oriental-systems/internal/http/response/shopping_cart"
	"oriental-systems/internal/logger"
	shoppingcartmapper "oriental-systems/internal/mapper/shopping_cart"
	shoppingcartmodel "oriental-systems/models/shopping_cart"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ShoppingCartRepository interface {
	Create(ctx context.Context, tx pgx.Tx, payload shoppingcartrequest.ShoppingCartRequest) (shoppingcartmodel.ShoppingCartModel, error)
	CreateItem(ctx context.Context, tx pgx.Tx, payload shoppingcartrequest.ShoppingCartItemsRequest) error
	Update(ctx context.Context, tx pgx.Tx, payload shoppingcartrequest.ShoppingCartRequest, shoppingCartID int) (shoppingcartmodel.ShoppingCartModel, error)
	FindById(ctx context.Context, shoppingCartID int) (*shoppingcartmodel.ShoppingCartModel, error)
}

type ShoppingCartService struct {
	db         *pgxpool.Pool
	repository ShoppingCartRepository
}

func NewShoppingCartService(db *pgxpool.Pool, repository ShoppingCartRepository) *ShoppingCartService {
	return &ShoppingCartService{
		db:         db,
		repository: repository,
	}
}

func (s *ShoppingCartService) Create(ctx context.Context, payload shoppingcartrequest.ShoppingCartRequest) (shoppingcartresponse.ShoppingCartResponse, error) {
	validation := payload.Validated()

	if len(validation) > 0 {
		return shoppingcartresponse.ShoppingCartResponse{}, apperrors.NewValidationError(validation)
	}

	var shoppingCart shoppingcartmodel.ShoppingCartModel
	var shoppingItemCart []shoppingcartmodel.ShoppingCartItemModel

	err := transactionhelper.WithTransaction(ctx, s.db, func(tx pgx.Tx) error {
		var err error

		shoppingCart, err = s.repository.Create(ctx, tx, payload)
		if err != nil {
			return err
		}

		var cartSubTotal float64
		var itemsTotal float64

		for _, item := range payload.Items {
			item.ShoppingCartID = shoppingCart.ID
			item.SubTotal = item.Amount * item.Price
			item.Total = item.SubTotal + item.Freight - item.Discount

			if item.Total < 0 {
				return apperrors.NewValidationError(apperrors.ValidationErrors{
					"items": {"O desconto de um item não pode superar seu valor com frete."},
				})
			}

			if err := s.repository.CreateItem(ctx, tx, item); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		logger.Error("Erro ao criar o produto:", err)
		return shoppingcartresponse.ShoppingCartResponse{}, err
	}

	return shoppingcartmapper.ToShoppingCartResponse(shoppingCart, shoppingItemCart), nil
}

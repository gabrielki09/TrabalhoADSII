package services

import (
	"context"
	"errors"
	"oriental-systems/internal/apperrors"
	transactionhelper "oriental-systems/internal/helpers/transaction"
	shoppingcartrequest "oriental-systems/internal/http/request/shopping_cart"
	paymentshoppingcartrequest "oriental-systems/internal/http/request/shopping_cart/payment"
	shoppingcartresponse "oriental-systems/internal/http/response/shopping_cart"
	"oriental-systems/internal/logger"
	shoppingcartmapper "oriental-systems/internal/mapper/shopping_cart"
	shoppingcartmodel "oriental-systems/models/shopping_cart"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ShoppingCartRepository interface {
	Create(ctx context.Context, tx pgx.Tx, payload shoppingcartrequest.ShoppingCartRequest) (shoppingcartmodel.ShoppingCartModel, error)
	//Update(ctx context.Context, payload shoppingcartrequest.ShoppingCartRequest, shoppingCartID int) (shoppingcartmodel.ShoppingCartModel, error)
	UpdateTotals(ctx context.Context, tx pgx.Tx, shoppingCartID int, cartSubTotal, cartTotal float64) (shoppingcartmodel.ShoppingCartModel, error)
	FindById(ctx context.Context, shoppingCartID int) (*shoppingcartmodel.ShoppingCartModel, error)
	FindForUpdate(ctx context.Context, tx pgx.Tx, shoppingCartID int) (shoppingcartmodel.ShoppingCartModel, error)
	PayShoppingCart(ctx context.Context, tx pgx.Tx, payload paymentshoppingcartrequest.PaymentShoppingCartRequest) (shoppingcartmodel.ShoppingCartModel, error)
	TransformOrder(ctx context.Context, tx pgx.Tx, shoppingCartID int, payload shoppingcartrequest.ShoppingCartRequest) (int, error)
}

type ShoppingCartItemsRepository interface {
	CreateItem(ctx context.Context, tx pgx.Tx, payload shoppingcartrequest.ShoppingCartItemsRequest) (float64, float64, error)
	UpdateItem(ctx context.Context, tx pgx.Tx, shoppingCartID int) error
	DeleteItem(ctx context.Context, tx pgx.Tx, shoppingCartID, productID int) error
}

type ProductRepository interface {
	DiscountAmount(ctx context.Context, tx pgx.Tx, productID int, amount float64) error
}

type PaymentRepository interface {
	Create(ctx context.Context, tx pgx.Tx, orderID, paymentFormID int, amountPaid float64) error
}

type ShoppingCartService struct {
	db                          *pgxpool.Pool
	repository                  ShoppingCartRepository
	productRepository           ProductRepository
	shoppingCartItemsRepository ShoppingCartItemsRepository
	paymentRepository           PaymentRepository
}

func NewShoppingCartService(
	db *pgxpool.Pool,
	repository ShoppingCartRepository,
	productRepository ProductRepository,
	shoppingCartItemsRepository ShoppingCartItemsRepository,
	paymentRepository PaymentRepository,
) *ShoppingCartService {
	return &ShoppingCartService{
		db:                          db,
		repository:                  repository,
		productRepository:           productRepository,
		shoppingCartItemsRepository: shoppingCartItemsRepository,
		paymentRepository:           paymentRepository,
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

			if item.Delete {
				if err := s.shoppingCartItemsRepository.DeleteItem(ctx, tx, item.ShoppingCartID, item.ProductID); err != nil {
					return apperrors.NewValidationError(apperrors.ValidationErrors{
						"item": {"Erro ao remover item da venda."},
					})
				}

				continue
			}

			if item.Total < 0 {
				return apperrors.NewValidationError(apperrors.ValidationErrors{
					"items": {"O desconto de um item não pode superar seu valor com frete."},
				})
			}

			itemSubTotal, itemTotal, err := s.shoppingCartItemsRepository.CreateItem(ctx, tx, item)
			if err != nil {
				return err
			}

			cartSubTotal += itemSubTotal
			itemsTotal += itemTotal
		}

		cartTotal := itemsTotal + payload.Freight - payload.Discount

		if cartTotal < 0 {
			return apperrors.NewValidationError(apperrors.ValidationErrors{
				"discount": {"O desconto do carrinho não pode superar o total."},
			})
		}

		shoppingCart, err = s.repository.UpdateTotals(
			ctx, tx, shoppingCart.ID, cartSubTotal, cartTotal,
		)

		return err
	})

	if err != nil {
		logger.Error("Erro ao criar o carrinho de compras:", err)
		return shoppingcartresponse.ShoppingCartResponse{}, err
	}

	return shoppingcartmapper.ToShoppingCartResponse(shoppingCart, shoppingItemCart), nil
}

func (s *ShoppingCartService) PayShoppingCart(ctx context.Context, payload paymentshoppingcartrequest.PaymentShoppingCartRequest) (shoppingcartresponse.ShoppingCartResponse, error) {
	validation := payload.Validated()

	if len(validation) > 0 {
		return shoppingcartresponse.ShoppingCartResponse{}, apperrors.NewValidationError(validation)
	}

	var shoppingCart shoppingcartmodel.ShoppingCartModel

	err := transactionhelper.WithTransaction(ctx, s.db, func(tx pgx.Tx) error {
		var err error

		shoppingCart, err := s.repository.FindForUpdate(ctx, tx, payload.ShoppingCartID)
		if err != nil {
			return err
		}

		if shoppingCart.DeletedAt != nil {
			return errors.New("a venda já está cancelada.")
		}

		if shoppingCart.Status == shoppingcartmodel.Paid {
			return errors.New("a venda já está paga.")
		}

		if payload.Amount < shoppingCart.Total {
			return errors.New("o pagamento informado é menor que o valor da venda.")
		}

		for _, item := range *shoppingCart.Items {
			if err := s.productRepository.DiscountAmount(ctx, tx, item.ProductID, item.Amount); err != nil {
				return err
			}

			if err := s.shoppingCartItemsRepository.UpdateItem(ctx, tx, item.ShoppingCartID); err != nil {
				return err
			}
		}

		orderID, err := s.repository.TransformOrder(ctx, tx, shoppingCart.ID, shoppingcartrequest.ShoppingCartRequest{
			Discount: shoppingCart.Discount,
			Freight:  shoppingCart.Freight,
			SubTotal: shoppingCart.SubTotal,
			Total:    shoppingCart.Total,
		})
		if err != nil {
			return err
		}

		if err := s.paymentRepository.Create(ctx, tx, orderID, payload.PaymentFormID, payload.Amount); err != nil {
			return err
		}

		shoppingCart, err = s.repository.PayShoppingCart(ctx, tx, payload)

		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		logger.Error("Erro ao pagar o carrinho de compras:", err)
		return shoppingcartresponse.ShoppingCartResponse{}, err
	}

	return shoppingcartmapper.ToShoppingCartResponse(shoppingCart, *shoppingCart.Items), nil
}

/*
func (s *ShoppingCartService) Update(
	ctx context.Context,
	payload shoppingcartrequest.ShoppingCartRequest,
	shoppingCartID int,
) (shoppingcartresponse.ShoppingCartResponse, error) {
	validation := payload.Validated()

	if len(validation) > 0 {
		return shoppingcartresponse.ShoppingCartResponse{}, apperrors.NewValidationError(validation)
	}

	shoppingCart, err := s.repository.Update(ctx, payload, shoppingCartID)
	if err != nil {
		return shoppingcartresponse.ShoppingCartResponse{}, err
	}

	return shoppingcartmapper.ToShoppingCartResponse(shoppingCart, *shoppingCart.Items), nil
}
*/

package product

import (
	"context"
	"sync"

	"go-bff-kit/internal/client/product_api"
	"go-bff-kit/internal/errorx"
	"go-bff-kit/internal/service/user"
)

const (
	ErrFetchSellerFailed = "failed to fetch seller details"
)

type Service struct {
	productClient *product_api.Client
	userService   *user.Service
}

func NewService(pc *product_api.Client, us *user.Service) *Service {
	return &Service{
		productClient: pc,
		userService:   us,
	}
}

func (s *Service) GetMobileDetails(ctx context.Context, productID int) (*MobileResponse, error) {
	product, err := s.productClient.GetProduct(ctx, productID)
	if err != nil {
		return nil, err
	}

	return mapToMobileResponse(product), nil
}

func (s *Service) GetWebDetails(ctx context.Context, productID int) (*WebResponse, error) {
	var (
		product *product_api.Product
		u       *user.User
		errP    error
		errU    error
		wg      sync.WaitGroup
	)

	wg.Add(2)

	// Fetch Product
	go func() {
		defer wg.Done()
		product, errP = s.productClient.GetProduct(ctx, productID)
	}()

	// Fetch Seller (User) - simulating relation
	userID := (productID % 10) + 1
	go func() {
		defer wg.Done()
		u, errU = s.userService.GetUser(ctx, userID)
	}()

	wg.Wait()

	if errP != nil {
		return nil, errP
	}

	if errU != nil {
		return nil, errorx.NewDependencyError(errU, ErrFetchSellerFailed)
	}

	return mapToWebResponse(product, u), nil
}

func (s *Service) ListProducts(ctx context.Context) ([]Product, error) {
	products, err := s.productClient.ListProducts(ctx)
	if err != nil {
		return nil, err
	}

	var res []Product
	for _, p := range products {
		res = append(res, mapToProduct(&p))
	}

	return res, nil
}

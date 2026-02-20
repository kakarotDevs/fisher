package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/kakarotDevs/mygoilerplate/internal/model"
)

type ShopService struct {
	catalogPath string
	mu          sync.RWMutex
	products    []*model.Product
	bySlug      map[string]*model.Product
	byID        map[string]*model.Product
}

func NewShopService(contentPath string) *ShopService {
	catalogPath := filepath.Join(contentPath, "shop", "products.json")
	service := &ShopService{
		catalogPath: catalogPath,
		products:    []*model.Product{},
		bySlug:      map[string]*model.Product{},
		byID:        map[string]*model.Product{},
	}

	_ = service.LoadCatalog()
	return service
}

func (s *ShopService) LoadCatalog() error {
	content, err := os.ReadFile(s.catalogPath)
	if err != nil {
		return err
	}

	var products []*model.Product
	if err := json.Unmarshal(content, &products); err != nil {
		return err
	}

	bySlug := map[string]*model.Product{}
	byID := map[string]*model.Product{}

	for _, product := range products {
		if product.Currency == "" {
			product.Currency = "usd"
		}
		product.Slug = strings.Trim(product.Slug, "/")
		bySlug[product.Slug] = product
		byID[product.ID] = product
	}

	s.mu.Lock()
	s.products = products
	s.bySlug = bySlug
	s.byID = byID
	s.mu.Unlock()

	return nil
}

func (s *ShopService) Products() ([]*model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.products) == 0 {
		return nil, fmt.Errorf("no products available")
	}
	return s.products, nil
}

func (s *ShopService) FeaturedProducts() ([]*model.Product, error) {
	products, err := s.Products()
	if err != nil {
		return nil, err
	}

	featured := []*model.Product{}
	for _, product := range products {
		if product.Featured {
			featured = append(featured, product)
		}
	}
	return featured, nil
}

func (s *ShopService) ProductBySlug(slug string) (*model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	product, ok := s.bySlug[strings.Trim(slug, "/")]
	if !ok {
		return nil, fmt.Errorf("product not found")
	}
	return product, nil
}

func (s *ShopService) ProductByID(id string) (*model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	product, ok := s.byID[id]
	if !ok {
		return nil, fmt.Errorf("product not found")
	}
	return product, nil
}

func (s *ShopService) Categories() ([]string, error) {
	products, err := s.Products()
	if err != nil {
		return nil, err
	}

	catSet := map[string]struct{}{}
	for _, product := range products {
		if product.Category != "" {
			catSet[product.Category] = struct{}{}
		}
	}

	cats := make([]string, 0, len(catSet))
	for cat := range catSet {
		cats = append(cats, cat)
	}
	sort.Strings(cats)
	return cats, nil
}

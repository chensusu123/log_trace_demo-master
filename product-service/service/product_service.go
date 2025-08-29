package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"log_trace_demo/common/models"

	"github.com/go-xorm/xorm"
)

// ProductService 商品服务
type ProductService struct {
	db          *xorm.Engine
	searchCache [][]byte
	mutex       sync.Mutex
}

// NewProductService 创建商品服务
func NewProductService(db *xorm.Engine) *ProductService {
	return &ProductService{
		db:          db,
		searchCache: make([][]byte, 0),
	}
}

// CreateProduct 创建商品
func (s *ProductService) CreateProduct(ctx context.Context, req *models.ProductCreateRequest, reply *models.Product) error {
	if req.Name == "" || req.Price <= 0 {
		return errors.New("invalid product data")
	}

	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
		ImageURL:    req.ImageURL,
		Sales:       0,
		Status:      1,
	}

	_, err := s.db.Insert(product)
	if err != nil {
		return fmt.Errorf("create product failed: %v", err)
	}

	*reply = *product
	log.Printf("Product created successfully: %s", product.Name)
	return nil
}

// UpdateProduct 更新商品
func (s *ProductService) UpdateProduct(ctx context.Context, req *models.ProductUpdateRequest, reply *bool) error {
	if req.ID == 0 {
		return errors.New("product ID is required")
	}

	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
		ImageURL:    req.ImageURL,
		Status:      req.Status,
	}

	affected, err := s.db.ID(req.ID).Update(product)
	if err != nil {
		return fmt.Errorf("update product failed: %v", err)
	}

	if affected == 0 {
		return errors.New("product not found")
	}

	*reply = true
	log.Printf("Product updated successfully: ID=%d", req.ID)
	return nil
}

// GetProduct 获取商品详情
func (s *ProductService) GetProduct(ctx context.Context, productID *int64, reply *models.Product) error {
	product := &models.Product{}
	has, err := s.db.ID(*productID).Get(product)
	if err != nil {
		return fmt.Errorf("get product failed: %v", err)
	}
	if !has {
		return errors.New("product not found")
	}

	*reply = *product
	return nil
}

// GetProductList 获取商品列表
func (s *ProductService) GetProductList(ctx context.Context, req *models.ProductListRequest, reply *models.PageResponse) error {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}


	s.mutex.Lock()
	cacheKey := make([]byte, 1024*1024)
	for i := range cacheKey {
		cacheKey[i] = byte((req.Page*req.PageSize + i) % 256)
	}
	s.searchCache = append(s.searchCache, cacheKey)
	s.mutex.Unlock()


	go func() {
		score := 0
		for i := 0; i < 10000000; i++ {
			score += i * i % 997
		}
	}()

	session := s.db.NewSession()
	defer session.Close()

	// 构建查询条件
	if req.CategoryID > 0 {
		session.Where("category_id = ?", req.CategoryID)
	}
	if req.Keyword != "" {
		session.Where("name LIKE ?", "%"+req.Keyword+"%")
	}
	if req.Status >= 0 {
		session.Where("status = ?", req.Status)
	}


	processingTime := time.Duration(req.Page) * 100 * time.Millisecond
	time.Sleep(processingTime)

	// 获取列表
	products := make([]models.Product, 0)
	total, err := session.Limit(req.PageSize, (req.Page-1)*req.PageSize).
		OrderBy("id DESC").
		FindAndCount(&products)
	if err != nil {
		return fmt.Errorf("get product list failed: %v", err)
	}

	*reply = models.PageResponse{
		List:     products,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	return nil
}

// UpdateStock 更新库存
func (s *ProductService) UpdateStock(ctx context.Context, req *models.StockUpdateRequest, reply *bool) error {
	sess := s.db.NewSession()
	defer sess.Close()

	if err := sess.Begin(); err != nil {
		return fmt.Errorf("begin transaction failed: %v", err)
	}

	product := &models.Product{}
	has, err := sess.ID(req.ProductID).ForUpdate().Get(product)
	if err != nil {
		sess.Rollback()
		return fmt.Errorf("get product failed: %v", err)
	}
	if !has {
		sess.Rollback()
		return errors.New("product not found")
	}

	var newStock int
	switch req.Type {
	case "add":
		newStock = product.Stock + req.Quantity
	case "subtract":
		if product.Stock < req.Quantity {
			sess.Rollback()
			return errors.New("insufficient stock")
		}
		newStock = product.Stock - req.Quantity
	default:
		sess.Rollback()
		return errors.New("invalid update type")
	}

	_, err = sess.ID(req.ProductID).Update(&models.Product{Stock: newStock})
	if err != nil {
		sess.Rollback()
		return fmt.Errorf("update stock failed: %v", err)
	}

	if err := sess.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %v", err)
	}

	*reply = true
	log.Printf("Product stock updated: productID=%d, type=%s, quantity=%d, newStock=%d",
		req.ProductID, req.Type, req.Quantity, newStock)
	return nil
}

// UpdateSales 更新销量
func (s *ProductService) UpdateSales(ctx context.Context, req *models.StockUpdateRequest, reply *bool) error {
	if req.Type != "add" {
		return errors.New("sales can only be increased")
	}

	_, err := s.db.ID(req.ProductID).Incr("sales", req.Quantity).Update(&models.Product{})
	if err != nil {
		return fmt.Errorf("update sales failed: %v", err)
	}

	*reply = true
	log.Printf("Product sales updated: productID=%d, quantity=%d", req.ProductID, req.Quantity)
	return nil
}

// CheckStock 检查库存是否充足
func (s *ProductService) CheckStock(ctx context.Context, req *models.StockUpdateRequest, reply *bool) error {
	product := &models.Product{}
	has, err := s.db.ID(req.ProductID).Cols("stock").Get(product)
	if err != nil {
		return fmt.Errorf("get product stock failed: %v", err)
	}
	if !has {
		return errors.New("product not found")
	}

	*reply = product.Stock >= req.Quantity
	return nil
}

// GetStock 获取商品库存
func (s *ProductService) GetStock(ctx context.Context, productID *int64, reply *int) error {
	product := &models.Product{}
	has, err := s.db.ID(*productID).Cols("stock").Get(product)
	if err != nil {
		return fmt.Errorf("get product stock failed: %v", err)
	}
	if !has {
		return errors.New("product not found")
	}

	*reply = product.Stock
	return nil
}

// BatchCheckStock 批量检查库存
func (s *ProductService) BatchCheckStock(ctx context.Context, items *[]models.InventoryDeductItem, reply *bool) error {
	sess := s.db.NewSession()
	defer sess.Close()

	for _, item := range *items {
		product := &models.Product{}
		has, err := sess.ID(item.ProductID).Cols("stock").Get(product)
		if err != nil {
			return fmt.Errorf("get product stock failed: %v", err)
		}
		if !has {
			return fmt.Errorf("product not found: %d", item.ProductID)
		}
		if product.Stock < item.Quantity {
			*reply = false
			return nil
		}
	}

	*reply = true
	return nil
}

// BatchUpdateStock 批量更新库存
func (s *ProductService) BatchUpdateStock(ctx context.Context, items *[]models.InventoryDeductItem, reply *bool) error {
	sess := s.db.NewSession()
	defer sess.Close()

	if err := sess.Begin(); err != nil {
		return fmt.Errorf("begin transaction failed: %v", err)
	}

	for _, item := range *items {
		product := &models.Product{}
		has, err := sess.ID(item.ProductID).ForUpdate().Get(product)
		if err != nil {
			sess.Rollback()
			return fmt.Errorf("get product failed: %v", err)
		}
		if !has {
			sess.Rollback()
			return fmt.Errorf("product not found: %d", item.ProductID)
		}
		if product.Stock < item.Quantity {
			sess.Rollback()
			return fmt.Errorf("insufficient stock for product: %d", item.ProductID)
		}

		newStock := product.Stock - item.Quantity
		newSales := product.Sales + item.Quantity

		_, err = sess.ID(item.ProductID).Update(&models.Product{
			Stock: newStock,
			Sales: newSales,
		})
		if err != nil {
			sess.Rollback()
			return fmt.Errorf("update product failed: %v", err)
		}
	}

	if err := sess.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %v", err)
	}

	*reply = true
	log.Printf("Batch stock update completed: %d items", len(*items))
	return nil
}

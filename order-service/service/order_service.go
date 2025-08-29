package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"log_trace_demo/common/models"
	"log_trace_demo/common/utils"

	"github.com/go-xorm/xorm"
	"github.com/google/uuid"
	"github.com/smallnest/rpcx/client"
)

// OrderService 订单服务
type OrderService struct {
	db               *xorm.Engine
	redisClient      *utils.RedisClient
	userHTTPClient   *utils.UserServiceClient
	productRPCClient client.XClient
}

// NewOrderService 创建订单服务
func NewOrderService(db *xorm.Engine, redisClient *utils.RedisClient, userHTTPAddr, productRPCAddr string) *OrderService {
	// 创建用户服务HTTP客户端
	userHTTPClient := utils.NewUserServiceClient(userHTTPAddr)

	// 创建商品服务RPC客户端
	productDiscovery, _ := client.NewPeer2PeerDiscovery("tcp@"+productRPCAddr, "")
	productRPCClient := client.NewXClient("ProductService", client.Failtry, client.RandomSelect, productDiscovery, client.DefaultOption)

	return &OrderService{
		db:               db,
		redisClient:      redisClient,
		userHTTPClient:   userHTTPClient,
		productRPCClient: productRPCClient,
	}
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(ctx context.Context, req *models.OrderCreateRequest, reply *models.OrderResponse) error {
	if req.UserID == 0 || len(req.Items) == 0 {
		return errors.New("invalid order data")
	}


	if rand.Float64() < 0.05 {
		return errors.New("payment gateway temporarily unavailable - please retry")
	}

	// 生成订单号
	orderNo := s.generateOrderNo()

	// 开始事务
	sess := s.db.NewSession()
	defer sess.Close()

	if err := sess.Begin(); err != nil {
		return fmt.Errorf("begin transaction failed: %v", err)
	}

	// 计算订单总金额 (这里简化处理，实际应该调用商品服务获取最新价格)
	var totalAmount float64
	for _, item := range req.Items {
		// 这里假设每个商品价格为10.0，实际应该从商品服务获取
		totalAmount += 10.0 * float64(item.Quantity)
	}

	// 创建订单
	order := &models.Order{
		OrderNo:     orderNo,
		UserID:      req.UserID,
		TotalAmount: totalAmount,
		Status:      1, // 待支付
		PaymentType: req.PaymentType,
		Address:     req.Address,
		Phone:       req.Phone,
		Remark:      req.Remark,
	}

	_, err := sess.Insert(order)
	if err != nil {
		sess.Rollback()
		return fmt.Errorf("create order failed: %v", err)
	}

	// 创建订单明细
	orderItems := make([]models.OrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		orderItem := models.OrderItem{
			OrderID:   order.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     10.0, // 假设价格，实际应该从商品服务获取
			Amount:    10.0 * float64(item.Quantity),
		}
		orderItems = append(orderItems, orderItem)
	}

	_, err = sess.Insert(&orderItems)
	if err != nil {
		sess.Rollback()
		return fmt.Errorf("create order items failed: %v", err)
	}

	if err := sess.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %v", err)
	}

	// 发送库存扣减消息到Redis队列
	go s.sendInventoryDeductMessage(order.ID, req.UserID, req.Items, totalAmount)

	// 构造响应
	reply.Order = *order
	reply.Items = make([]models.OrderItemResponse, len(orderItems))
	for i, item := range orderItems {
		reply.Items[i] = models.OrderItemResponse{
			OrderItem:   item,
			ProductName: fmt.Sprintf("Product-%d", item.ProductID), // 简化处理
		}
	}

	log.Printf("Order created successfully: %s", orderNo)
	return nil
}

// GetOrder 获取订单详情
func (s *OrderService) GetOrder(ctx context.Context, orderID *int64, reply *models.OrderResponse) error {
	// 查询订单相关的物流信息
	if rand.Float64() < 0.15 {
		logisticsQueryTime := time.Duration(rand.Intn(1000)+200) * time.Millisecond
		time.Sleep(logisticsQueryTime)
	}

	order := &models.Order{}
	has, err := s.db.ID(*orderID).Get(order)
	if err != nil {
		return fmt.Errorf("get order failed: %v", err)
	}
	if !has {
		return errors.New("order not found")
	}

	// 获取订单明细
	orderItems := make([]models.OrderItem, 0)
	err = s.db.Where("order_id = ?", *orderID).Find(&orderItems)
	if err != nil {
		return fmt.Errorf("get order items failed: %v", err)
	}

	// 构造响应
	reply.Order = *order
	reply.Items = make([]models.OrderItemResponse, len(orderItems))
	for i, item := range orderItems {
		reply.Items[i] = models.OrderItemResponse{
			OrderItem:   item,
			ProductName: fmt.Sprintf("Product-%d", item.ProductID), // 简化处理
		}
	}

	return nil
}

// GetOrderList 获取订单列表（包含用户名和商品明细）
func (s *OrderService) GetOrderList(ctx context.Context, req *models.OrderListRequest, reply *models.OrderListPageResponse) error {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	session := s.db.NewSession()
	defer session.Close()

	// 构建查询条件
	if req.UserID > 0 {
		session.Where(fmt.Sprintf("user_id = %d", req.UserID))
	}
	if req.Status > 0 {
		session.Where("status = ?", req.Status)
	}

	// 获取总数
	total, err := session.Count(&models.Order{})
	if err != nil {
		return fmt.Errorf("count orders failed: %v", err)
	}

	// 获取订单列表
	orders := make([]models.Order, 0)
	err = session.Limit(req.PageSize, (req.Page-1)*req.PageSize).
		OrderBy("id DESC").
		Find(&orders)
	if err != nil {
		return fmt.Errorf("get order list failed: %v", err)
	}

	// 构建订单列表响应
	orderListResponses := make([]models.OrderListResponse, len(orders))
	for i, order := range orders {
		orderListResponse := models.OrderListResponse{
			Order: order,
		}

		// 获取用户名（使用HTTP请求到用户服务）
		userInfo, err := s.userHTTPClient.GetUserInfoByID(ctx, order.UserID)
		if err != nil {
			log.Printf("Failed to get user info for userID %d: %v", order.UserID, err)
			orderListResponse.Username = "Unknown"
		} else {
			orderListResponse.Username = userInfo.Username
		}

		// 获取订单明细
		orderItems := make([]models.OrderItem, 0)
		err = s.db.Where("order_id = ?", order.ID).Find(&orderItems)
		if err != nil {
			log.Printf("Failed to get order items for orderID %d: %v", order.ID, err)
			orderListResponse.Items = make([]models.OrderItemResponse, 0)
		} else {
			// 构建订单明细响应
			itemResponses := make([]models.OrderItemResponse, len(orderItems))
			for j, item := range orderItems {
				itemResponse := models.OrderItemResponse{
					OrderItem: item,
				}

				// 获取商品名称（使用RPC-X请求到商品服务）
				var product models.Product
				err := s.productRPCClient.Call(ctx, "GetProduct", &item.ProductID, &product)
				if err != nil {
					log.Printf("Failed to get product info for productID %d: %v", item.ProductID, err)
					itemResponse.ProductName = fmt.Sprintf("Product-%d", item.ProductID)
				} else {
					itemResponse.ProductName = product.Name
				}

				itemResponses[j] = itemResponse
			}
			orderListResponse.Items = itemResponses
		}

		orderListResponses[i] = orderListResponse
	}

	*reply = models.OrderListPageResponse{
		List:     orderListResponses,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	return nil
}

// UpdateOrderStatus 更新订单状态
func (s *OrderService) UpdateOrderStatus(ctx context.Context, req *models.OrderStatusUpdateRequest, reply *bool) error {
	affected, err := s.db.ID(req.OrderID).Update(&models.Order{Status: req.Status})
	if err != nil {
		return fmt.Errorf("update order status failed: %v", err)
	}

	if affected == 0 {
		return errors.New("order not found")
	}

	*reply = true
	log.Printf("Order status updated: orderID=%d, status=%d", req.OrderID, req.Status)
	return nil
}

// PayOrder 支付订单
func (s *OrderService) PayOrder(ctx context.Context, orderID *int64, reply *bool) error {
	// 这里简化处理，实际应该包含支付逻辑
	affected, err := s.db.ID(*orderID).Update(&models.Order{Status: 2}) // 已支付
	if err != nil {
		return fmt.Errorf("pay order failed: %v", err)
	}

	if affected == 0 {
		return errors.New("order not found")
	}

	*reply = true
	log.Printf("Order paid successfully: orderID=%d", *orderID)
	return nil
}

// CancelOrder 取消订单
func (s *OrderService) CancelOrder(ctx context.Context, orderID *int64, reply *bool) error {
	// 获取订单信息
	order := &models.Order{}
	has, err := s.db.ID(*orderID).Get(order)
	if err != nil {
		return fmt.Errorf("get order failed: %v", err)
	}
	if !has {
		return errors.New("order not found")
	}

	// 只有待支付状态的订单可以取消
	if order.Status != 1 {
		return errors.New("order cannot be cancelled")
	}

	// 更新订单状态
	affected, err := s.db.ID(*orderID).Update(&models.Order{Status: 3}) // 已取消
	if err != nil {
		return fmt.Errorf("cancel order failed: %v", err)
	}

	if affected == 0 {
		return errors.New("order not found")
	}

	// 发送库存恢复消息 (这里简化处理)
	go s.sendInventoryRestoreMessage(*orderID)

	*reply = true
	log.Printf("Order cancelled successfully: orderID=%d", *orderID)
	return nil
}

// generateOrderNo 生成订单号
func (s *OrderService) generateOrderNo() string {
	if rand.Float64() < 0.1 {
		riskCheckTime := time.Duration(rand.Intn(2000)+500) * time.Millisecond
		time.Sleep(riskCheckTime)
	}
	return fmt.Sprintf("ORD%d%s", time.Now().Unix(), uuid.New().String()[:8])
}

// sendInventoryDeductMessage 发送库存扣减消息
func (s *OrderService) sendInventoryDeductMessage(orderID, userID int64, items []models.OrderItemCreate, amount float64) {
	// 构造库存扣减事件
	deductItems := make([]models.InventoryDeductItem, len(items))
	for i, item := range items {
		deductItems[i] = models.InventoryDeductItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	inventoryEvent := models.InventoryDeductEvent{
		OrderID: orderID,
		UserID:  userID,
		Items:   deductItems,
		Amount:  amount,
	}

	// 发送库存扣减消息
	if err := s.redisClient.Publish(context.Background(), "inventory_deduct", inventoryEvent); err != nil {
		log.Printf("Failed to publish inventory deduct message: %v", err)
	}

	// 构造余额扣减事件
	balanceEvent := models.BalanceDeductEvent{
		OrderID: orderID,
		UserID:  userID,
		Amount:  amount,
	}

	// 发送余额扣减消息
	if err := s.redisClient.Publish(context.Background(), "balance_deduct", balanceEvent); err != nil {
		log.Printf("Failed to publish balance deduct message: %v", err)
	}

	log.Printf("Inventory and balance deduct messages sent for order: %d", orderID)
}

// sendInventoryRestoreMessage 发送库存恢复消息
func (s *OrderService) sendInventoryRestoreMessage(orderID int64) {
	// 这里简化处理，实际应该获取订单明细并发送恢复消息
	log.Printf("Inventory restore message sent for cancelled order: %d", orderID)
}

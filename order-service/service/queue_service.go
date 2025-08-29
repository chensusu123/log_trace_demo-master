package service

import (
	"context"
	"encoding/json"
	"log"

	"github.com/smallnest/rpcx/client"
	"log_trace_demo/common/models"
	"log_trace_demo/common/utils"
)

// QueueService 消息队列服务
type QueueService struct {
	redisClient      *utils.RedisClient
	userHTTPClient   *utils.UserServiceClient
	productRPCClient client.XClient
}

// NewQueueService 创建消息队列服务
func NewQueueService(redisClient *utils.RedisClient, userHTTPAddr, productRPCAddr string) *QueueService {
	// 创建用户服务HTTP客户端
	userHTTPClient := utils.NewUserServiceClient(userHTTPAddr)

	// 创建商品服务RPC客户端
	productDiscovery, _ := client.NewPeer2PeerDiscovery("tcp@"+productRPCAddr[4:], "")
	productRPCClient := client.NewXClient("ProductService", client.Failtry, client.RandomSelect, productDiscovery, client.DefaultOption)

	return &QueueService{
		redisClient:      redisClient,
		userHTTPClient:   userHTTPClient,
		productRPCClient: productRPCClient,
	}
}

// StartConsumer 启动消息消费者
func (s *QueueService) StartConsumer() {
	go s.consumeInventoryDeduct()
	go s.consumeBalanceDeduct()
	log.Println("Message queue consumers started")
}

// consumeInventoryDeduct 消费库存扣减消息
func (s *QueueService) consumeInventoryDeduct() {
	pubsub := s.redisClient.Subscribe(context.Background(), "inventory_deduct")
	defer pubsub.Close()

	ch := pubsub.Channel()
	for msg := range ch {
		var event models.InventoryDeductEvent
		if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
			log.Printf("Failed to unmarshal inventory deduct event: %v", err)
			continue
		}

		s.handleInventoryDeduct(&event)
	}
}

// consumeBalanceDeduct 消费余额扣减消息
func (s *QueueService) consumeBalanceDeduct() {
	pubsub := s.redisClient.Subscribe(context.Background(), "balance_deduct")
	defer pubsub.Close()

	ch := pubsub.Channel()
	for msg := range ch {
		var event models.BalanceDeductEvent
		if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
			log.Printf("Failed to unmarshal balance deduct event: %v", err)
			continue
		}

		s.handleBalanceDeduct(&event)
	}
}

// handleInventoryDeduct 处理库存扣减
func (s *QueueService) handleInventoryDeduct(event *models.InventoryDeductEvent) {
	log.Printf("Processing inventory deduct for order: %d", event.OrderID)

	ctx := context.Background()

	// 批量检查库存是否充足
	var checkResult bool
	err := s.productRPCClient.Call(ctx, "BatchCheckStock", &event.Items, &checkResult)
	if err != nil {
		log.Printf("Failed to check stock: %v", err)
		s.handleInventoryDeductFailed(event.OrderID, "库存检查失败")
		return
	}

	if !checkResult {
		log.Printf("Insufficient stock for order: %d", event.OrderID)
		s.handleInventoryDeductFailed(event.OrderID, "库存不足")
		return
	}

	// 批量扣减库存
	var deductResult bool
	err = s.productRPCClient.Call(ctx, "BatchUpdateStock", &event.Items, &deductResult)
	if err != nil {
		log.Printf("Failed to deduct stock: %v", err)
		s.handleInventoryDeductFailed(event.OrderID, "库存扣减失败")
		return
	}

	if !deductResult {
		log.Printf("Stock deduction failed for order: %d", event.OrderID)
		s.handleInventoryDeductFailed(event.OrderID, "库存扣减失败")
		return
	}

	log.Printf("Inventory deducted successfully for order: %d", event.OrderID)
}

// handleBalanceDeduct 处理余额扣减
func (s *QueueService) handleBalanceDeduct(event *models.BalanceDeductEvent) {
	log.Printf("Processing balance deduct for order: %d", event.OrderID)

	ctx := context.Background()

	// 扣减用户余额
	req := models.BalanceUpdateRequest{
		UserID: event.UserID,
		Amount: event.Amount,
		Type:   "subtract",
	}

	result, err := s.userHTTPClient.UpdateBalance(ctx, &req)
	if err != nil {
		log.Printf("Failed to deduct balance: %v", err)
		s.handleBalanceDeductFailed(event.OrderID, "余额扣减失败")
		return
	}

	if !result {
		log.Printf("Balance deduction failed for order: %d", event.OrderID)
		s.handleBalanceDeductFailed(event.OrderID, "余额不足或扣减失败")
		return
	}

	log.Printf("Balance deducted successfully for order: %d", event.OrderID)
}

// handleInventoryDeductFailed 处理库存扣减失败
func (s *QueueService) handleInventoryDeductFailed(orderID int64, reason string) {
	// 这里可以发送订单状态更新消息或直接调用订单服务更新状态
	log.Printf("Inventory deduct failed for order %d: %s", orderID, reason)

	// 发布订单处理失败消息
	failureEvent := map[string]interface{}{
		"order_id": orderID,
		"type":     "inventory_deduct_failed",
		"reason":   reason,
	}

	if err := s.redisClient.Publish(context.Background(), "order_process_failed", failureEvent); err != nil {
		log.Printf("Failed to publish order failure message: %v", err)
	}
}

// handleBalanceDeductFailed 处理余额扣减失败
func (s *QueueService) handleBalanceDeductFailed(orderID int64, reason string) {
	// 这里可以发送订单状态更新消息或直接调用订单服务更新状态
	log.Printf("Balance deduct failed for order %d: %s", orderID, reason)

	// 发布订单处理失败消息
	failureEvent := map[string]interface{}{
		"order_id": orderID,
		"type":     "balance_deduct_failed",
		"reason":   reason,
	}

	if err := s.redisClient.Publish(context.Background(), "order_process_failed", failureEvent); err != nil {
		log.Printf("Failed to publish order failure message: %v", err)
	}
}

// Close 关闭RPC客户端
func (s *QueueService) Close() {
	// HTTP客户端不需要主动关闭
	// 只关闭RPC客户端
	if s.productRPCClient != nil {
		s.productRPCClient.Close()
	}
}

# 电商微服务系统 (E-commerce Microservices)

一个基于Go语言的现代化微服务电商系统，采用分布式架构设计，支持用户管理、商品管理、订单处理等核心功能。


## 🏗️ 项目架构

### 系统架构图

```
                        ┌─────────────────┐
                        │   客户端应用    │
                        └─────────────────┘
                                 │ HTTP API
                        ┌─────────────────┐
                        │   API网关/负载均衡│
                        └─────────────────┘
                                 │
              ┌──────────────────┼──────────────────┐
              │                  │                  │
    ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐
    │   用户服务      │ │   商品服务      │ │   订单服务      │
    │  (User Service) │ │(Product Service)│ │ (Order Service) │
    │   Port: 8081    │ │   Port: 8082    │ │   Port: 8083    │
    └─────────────────┘ └─────────────────┘ └─────────────────┘
              │                  │                  │
              └──────────────────┼──────────────────┘
                                 │
                    ┌────────────────────┐
                    │   数据存储层       │
                    │  MySQL + Redis     │
                    └────────────────────┘
```

### 服务架构特点

- **微服务架构**: 独立开发、部署、扩展
- **混合通信**: HTTP API + RPC + 消息队列
- **服务发现**: 基于配置的静态发现
- **数据一致性**: 最终一致性 + 分布式事务
- **高可用**: 服务隔离 + 熔断降级

## 🛠️ 技术栈

### 后端技术
- **开发语言**: Go 1.19+
- **Web框架**: Echo v4 (HTTP服务)
- **RPC框架**: RPCX v1.8+ (微服务通信)
- **数据库**: MySQL 5.6+ (主数据库)
- **缓存**: Redis 6.0+ (缓存和消息队列)
- **ORM**: XORM (数据库操作)
- **认证**: JWT (JSON Web Token)
- **配置管理**: Viper (配置文件管理)

### 工具和部署
- **容器化**: Docker + Docker Compose
- **构建工具**: Makefile
- **API测试**: REST Client (HTTP测试文件)
- **密码加密**: bcrypt
- **日志**: Echo内置日志 + 自定义日志

## ⚙️ 系统功能

### 用户服务 (User Service)
- ✅ 用户注册/登录
- ✅ 用户信息管理
- ✅ 用户余额管理
- ✅ JWT认证和授权
- ✅ 密码加密存储

### 商品服务 (Product Service)
- ✅ 商品增删改查
- ✅ 商品分类管理
- ✅ 库存管理
- ✅ 商品搜索和筛选
- ✅ 分页查询

### 订单服务 (Order Service)
- ✅ 订单创建和管理
- ✅ 订单状态跟踪
- ✅ 订单支付处理
- ✅ 库存扣减
- ✅ 余额扣减
- ✅ 消息队列处理

### 通用功能
- ✅ 健康检查接口
- ✅ 统一错误处理
- ✅ 分页响应
- ✅ 跨域支持(CORS)

## 📁 项目结构

```
log_trace_demo/
├── common/                 # 公共组件
│   ├── config/            # 配置管理
│   │   └── config.go
│   ├── models/            # 数据模型
│   │   ├── user.go        # 用户模型
│   │   ├── product.go     # 商品模型
│   │   ├── order.go       # 订单模型
│   │   └── response.go    # 响应模型
│   └── utils/             # 工具类
│       ├── crypto.go      # 加密工具
│       ├── db.go          # 数据库工具
│       ├── jwt.go         # JWT工具
│       ├── redis.go       # Redis工具
│       ├── http_client.go # HTTP客户端
│       └── user_client.go # 用户服务客户端
├── user-service/          # 用户服务
│   ├── config.yaml        # 本地配置
│   ├── config-kae.yaml    # 生产配置
│   ├── main.go           # 入口文件
│   ├── handler/          # HTTP处理器
│   │   └── user_handler.go
│   └── service/          # 业务逻辑
│       └── user_service.go
├── product-service/       # 商品服务
│   ├── config.yaml        # 本地配置
│   ├── config-kae.yaml    # 生产配置
│   ├── main.go           # 入口文件
│   ├── handler/          # HTTP处理器
│   │   └── product_handler.go
│   └── service/          # 业务逻辑
│       └── product_service.go
├── order-service/         # 订单服务
│   ├── config.yaml        # 本地配置
│   ├── config-kae.yaml    # 生产配置
│   ├── main.go           # 入口文件
│   ├── handler/          # HTTP处理器
│   │   └── order_handler.go
│   └── service/          # 业务逻辑
│       ├── order_service.go
│       └── queue_service.go
├── scripts/               # 脚本文件
│   ├── init.sql          # 数据库初始化脚本
│   ├── start.bat         # Windows启动脚本
│   ├── build.sh          # Linux编译脚本
│   └── http.test         # HTTP接口测试
├── go.mod                # Go模块文件
├── go.sum                # Go依赖文件
├── CHANGES.md            # 变更日志
└── README.md             # 项目文档
```

## 💻 环境要求

### 基础环境
- **Go**: 1.19 或更高版本
- **MySQL**: 5.6 或更高版本
- **Redis**: 6.0 或更高版本
- **Git**: 用于代码管理

### 开发工具 (推荐)
- **IDE**: VS Code / GoLand / Vim
- **API测试**: REST Client插件 / Postman
- **数据库管理**: MySQL Workbench / Navicat
- **Redis管理**: Redis Desktop Manager

### Docker环境 (可选)
- **Docker**: 20.10+
- **Docker Compose**: 2.0+

## 🚀 快速开始

### 方法一：本地开发环境

#### 1. 克隆项目
```bash
git clone <repository-url>
cd log_trace_demo
```

#### 2. 安装依赖
```bash
go mod download
go mod tidy
```

#### 3. 启动基础服务
```bash
# 启动 MySQL (端口 3306，用户名: root，密码: 123456)
# 启动 Redis (端口 6379，无密码)
```

#### 4. 初始化数据库
```bash
mysql -u root -p123456 < scripts/init.sql
```

#### 5. 使用快速启动脚本 (Windows)
```bash
cd scripts
start.bat
```

#### 6. 手动启动服务
```bash
# 方法 1: 使用 Makefile
make build  # 构建所有服务
make run    # 启动所有服务

# 方法 2: 手动启动
# 用户服务
cd user-service && go run main.go

# 商品服务  
cd product-service && go run main.go

# 订单服务
cd order-service && go run main.go
```

### 验证启动
服务启动后，访问以下健康检查接口确认服务正常：

- 用户服务: http://localhost:8081/health
- 商品服务: http://localhost:8082/health  
- 订单服务: http://localhost:8083/health

## 📚 API接口文档

### 用户服务 API (端口: 8081)

#### 1. 用户注册
```http
POST /api/v1/users/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "123456",
  "phone": "13800138000"
}
```

#### 2. 用户登录
```http
POST /api/v1/users/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "123456"
}

Response:
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

#### 3. 获取用户信息 (需要认证)
```http
GET /api/v1/users/profile
Authorization: Bearer <token>
```

#### 4. 获取用户余额 (需要认证)
```http
GET /api/v1/users/balance
Authorization: Bearer <token>
```

### 商品服务 API (端口: 8082)

#### 1. 获取商品列表
```http
GET /api/v1/products?page=1&page_size=10&category_id=1&keyword=手机
```

#### 2. 获取商品详情
```http
GET /api/v1/products/1
```

#### 3. 创建商品 (管理员功能)
```http
POST /api/v1/products
Content-Type: application/json

{
  "name": "iPhone 15",
  "description": "最新款iPhone",
  "price": 7999.00,
  "stock": 100,
  "category_id": 1,
  "image_url": "https://example.com/iphone15.jpg"
}
```

#### 4. 获取库存
```http
GET /api/v1/products/1/stock
```

### 订单服务 API (端口: 8083)

#### 1. 创建订单 (需要认证)
```http
POST /api/v1/orders
Content-Type: application/json
Authorization: Bearer <token>

{
  "items": [
    {
      "product_id": 1,
      "quantity": 2
    }
  ],
  "address": "北京市朝阳区测试地址",
  "phone": "13800138000",
  "payment_type": "alipay",
  "remark": "测试订单"
}
```

#### 2. 获取订单列表 (需要认证)
```http
GET /api/v1/orders?page=1&page_size=10&status=1
Authorization: Bearer <token>
```

#### 3. 获取订单详情 (需要认证)
```http
GET /api/v1/orders/1
Authorization: Bearer <token>
```

#### 4. 支付订单 (需要认证)
```http
POST /api/v1/orders/1/pay
Authorization: Bearer <token>
```

## 🚢 部署说明
### KAE 生产部署
请同学们自行完成

## ⚙️ 配置说明

### 配置文件结构

每个服务都有对应的配置文件：

- `config.yaml`: 本地开发环境配置
- `config-kae.yaml`: 生产环境配置

### 配置项说明

```yaml
# 服务器配置
server:
  host: "0.0.0.0"    # 监听地址
  port: "8081"       # 监听端口

# 数据库配置
database:
  driver: "mysql"              # 数据库类型
  host: "localhost"            # 数据库主机
  port: 3306                   # 数据库端口
  database: "ecommerce"        # 数据库名
  username: "root"             # 用户名
  password: "123456"           # 密码
  charset: "utf8mb4"           # 字符集

# Redis配置
redis:
  host: "localhost"    # Redis主机
  port: 6379          # Redis端口
  password: ""        # Redis密码
  db: 0              # 数据库索引

# RPC服务配置
rpc:
  user_service: "tcp@localhost:8001"      # 用户服务RPC地址
  product_service: "tcp@localhost:8002"   # 商品服务RPC地址
  order_service: "tcp@localhost:8003"     # 订单服务RPC地址

# 服务HTTP配置 (用于服务间HTTP调用)
service:
  user_service_http: "http://localhost:8081"

# JWT配置
jwt:
  secret: "ecommerce_user_service_secret"   # JWT密钥
  expire_time: 86400                        # 过期时间(秒)
```

### 环境变量配置

Docker部署时支持通过环境变量覆盖配置：

```bash
# 数据库配置
DB_HOST=mysql
DB_PORT=3306
DB_USER=root
DB_PASSWORD=123456

# Redis配置
REDIS_HOST=redis
REDIS_PORT=6379

# 服务配置
USER_SERVICE_HTTP=http://user-service:8081
```

## 🧪 测试指南

### API接口测试

#### 1. 使用HTTP测试文件
项目提供了完整的HTTP测试文件 `scripts/test.http`：

```bash
# 使用 VS Code REST Client 插件 (推荐)
# 或 goland IDE 直接运行测试 (goland需要处理下变量问题)
```

#### 2. 使用curl命令
```bash
# 用户注册
curl -X POST http://localhost:8081/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"123456","phone":"13800138000"}'

# 用户登录
curl -X POST http://localhost:8081/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"123456"}'

# 获取商品列表
curl -X GET http://localhost:8082/api/v1/products
```


### 服务健康检查

```bash
# 检查所有服务状态
make status

# 手动检查各服务
curl http://localhost:8081/health  # 用户服务
curl http://localhost:8082/health  # 商品服务
curl http://localhost:8083/health  # 订单服务
```

## 🔄 服务间通信

### 通信架构

系统采用**混合通信架构**，根据不同场景选择最适合的通信方式：

```
订单服务 ──HTTP──> 用户服务 (余额扣减)
订单服务 ──RPC───> 商品服务 (库存管理)
各服务   ──消息队列──> 异步处理
```

### 通信方式详解

#### 1. HTTP API 调用
- **场景**: 订单服务调用用户服务
- **优点**: 易于测试、跨语言支持、监控友好
- **示例**: 订单创建时扣减用户余额

#### 2. RPC 调用
- **场景**: 订单服务调用商品服务
- **优点**: 高性能、强类型、双向流
- **示例**: 订单创建时检查库存

#### 3. 消息队列
- **场景**: 异步业务处理
- **优点**: 解耦、可靠性、削峰填谷
- **示例**: 订单创建后的异步库存扣减

### 服务发现

目前使用**静态配置**方式：
- 配置文件中指定服务地址
- Docker部署使用容器名作为主机名
- 支持负载均衡器代理

## 🗄️ 数据库设计
### 数据初始化

系统提供了完整的数据库初始化脚本 `scripts/init.sql`：
- 自动创建数据库和表结构
- 插入测试数据
- 创建必要的索引

### 数据一致性

#### 分布式事务处理
1. **订单创建流程**:
   - 创建订单记录
   - 异步扣减库存
   - 异步扣减余额
   - 最终一致性保证

2. **补偿机制**:
   - 库存扣减失败回滚
   - 余额不足取消订单
   - 定时任务处理异常订单

## 🔧 故障排除

### 常见问题

#### 1. 服务启动失败

**问题**: 服务无法启动
```bash
# 检查端口占用
netstat -tulpn | grep :8081

# 检查日志
tail -f logs/user-service.log
```

**解决方案**:
- 检查端口是否被占用
- 确认配置文件路径正确
- 检查数据库连接

#### 2. 数据库连接失败

**问题**: `Failed to connect to database`
```bash
# 测试数据库连接
mysql -h localhost -u root -p123456 -e "SELECT 1"
```

**解决方案**:
- 检查MySQL服务状态
- 验证数据库配置
- 确认数据库已创建

#### 3. Redis连接失败

**问题**: `Failed to connect to Redis`
```bash
# 测试Redis连接
redis-cli -h localhost -p 6379 ping
```

**解决方案**:
- 检查Redis服务状态
- 验证Redis配置
- 检查防火墙设置

#### 4. JWT认证失败

**问题**: `Invalid token`

**解决方案**:
- 检查token格式
- 验证token过期时间
- 确认JWT密钥配置

#### 5. 跨域问题

**问题**: `CORS error`

**解决方案**:
- 检查CORS中间件配置
- 确认允许的域名列表
- 验证请求头设置

### 日志分析

#### 日志级别
- `INFO`: 一般信息
- `WARN`: 警告信息
- `ERROR`: 错误信息
- `DEBUG`: 调试信息

#### 日志查看
```bash
# 查看实时日志
tail -f logs/service.log

# 查看错误日志
grep ERROR logs/service.log

# 查看最近100行日志
tail -n 100 logs/service.log
```


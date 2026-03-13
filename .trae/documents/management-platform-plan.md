# 管理平台网站开发计划

## 项目概述

构建一个完整的管理平台网站，包含账号登录、产品管理、验证码管理等功能。

## 技术栈

- **后端**: Go + Gin + Redis + PostgreSQL
- **前端**: Vite + Vue3 + TailwindCSS
- **部署**: Docker Compose (本地开发测试)

***

## 项目结构

```
next-media/
├── backend/                    # 后端代码
│   ├── cmd/                    # 应用入口
│   │   └── main.go
│   ├── internal/               # 内部代码
│   │   ├── config/            # 配置管理
│   │   ├── handler/           # HTTP处理器
│   │   │   ├── auth.go        # 认证相关
│   │   │   ├── product.go     # 产品管理
│   │   │   ├── code.go        # 验证码管理
│   │   │   └── security.go    # 安全API（验证等）
│   │   ├── middleware/        # 中间件
│   │   │   ├── auth.go        # JWT认证中间件
│   │   │   ├── cors.go        # CORS中间件
│   │   │   └── ratelimit.go   # 限流中间件
│   │   ├── model/             # 数据模型
│   │   │   ├── user.go
│   │   │   ├── product.go
│   │   │   └── code.go
│   │   ├── repository/        # 数据访问层
│   │   ├── service/           # 业务逻辑层
│   │   │   ├── auth.go
│   │   │   ├── product.go
│   │   │   ├── code.go
│   │   │   └── rsa.go        # RSA加解密服务
│   │   └── utils/            # 工具函数
│   ├── go.mod
│   └── go.sum
├── frontend/                  # 前端代码
│   ├── src/
│   │   ├── api/              # API请求
│   │   ├── components/       # 组件
│   │   ├── views/            # 页面视图
│   │   │   ├── Login.vue
│   │   │   ├── Dashboard.vue
│   │   │   ├── Product.vue
│   │   │   └── Code.vue
│   │   ├── router/           # 路由配置
│   │   ├── stores/           # Pinia状态管理
│   │   ├── App.vue
│   │   └── main.js
│   ├── package.json
│   ├── vite.config.js
│   └── tailwind.config.js
├── docker-compose.yml         # Docker编排
├── Dockerfile.backend         # 后端Dockerfile
├── Dockerfile.frontend        # 前端Dockerfile
└── .env.example              # 环境变量示例
```

***

## 数据库设计

### 用户表 (users)

| 字段          | 类型           | 说明              |
| ----------- | ------------ | --------------- |
| id          | UUID         | 主键              |
| username    | VARCHAR(50)  | 用户名，唯一          |
| password    | VARCHAR(255) | 密码哈希            |
| role        | VARCHAR(20)  | 角色 (admin/user) |
| created\_at | TIMESTAMP    | 创建时间            |
| updated\_at | TIMESTAMP    | 更新时间            |

### 产品表 (products)

| 字段          | 类型           | 说明        |
| ----------- | ------------ | --------- |
| id          | UUID         | 主键        |
| name        | VARCHAR(100) | 产品名称      |
| description | TEXT         | 产品描述      |
| status      | BOOLEAN      | 状态（启用/禁用） |
| created\_at | TIMESTAMP    | 创建时间      |
| updated\_at | TIMESTAMP    | 更新时间      |

### 验证码表 (codes)

| 字段            | 类型           | 说明                      |
| ------------- | ------------ | ----------------------- |
| id            | UUID         | 主键                      |
| product\_id   | UUID         | 关联产品ID                  |
| code          | VARCHAR(50)  | 验证码（唯一）                 |
| hwid          | VARCHAR(255) | 硬件ID（绑定后）               |
| status        | VARCHAR(20)  | 状态 (unused/used/banned) |
| is\_whitelist | BOOLEAN      | 是否白名单（白名单不验证HWID）       |
| created\_at   | TIMESTAMP    | 创建时间                    |
| updated\_at   | TIMESTAMP    | 更新时间                    |

***

## API设计

### 认证API (需JWT)

| 方法   | 路径                | 说明       |
| ---- | ----------------- | -------- |
| POST | /api/auth/login   | 用户登录     |
| POST | /api/auth/logout  | 用户登出     |
| GET  | /api/auth/profile | 获取当前用户信息 |

### 产品管理API (需JWT)

| 方法     | 路径                | 说明     |
| ------ | ----------------- | ------ |
| GET    | /api/products     | 获取产品列表 |
| POST   | /api/products     | 创建产品   |
| PUT    | /api/products/:id | 更新产品   |
| DELETE | /api/products/:id | 删除产品   |

### 验证码管理API (需JWT)

| 方法     | 路径                  | 说明      |
| ------ | ------------------- | ------- |
| GET    | /api/codes          | 获取验证码列表 |
| POST   | /api/codes/generate | 批量生成验证码 |
| PUT    | /api/codes/:id      | 更新验证码   |
| DELETE | /api/codes/:id      | 删除验证码   |
| GET    | /api/codes/export   | 导出验证码   |

### 安全API (RSA加密，公开访问)

| 方法   | 路径                       | 说明           |
| ---- | ------------------------ | ------------ |
| POST | /api/security/verify     | 验证验证码（RSA加密） |
| GET  | /api/security/public-key | 获取RSA公钥      |

***

## 实现步骤

### 第一阶段：项目初始化与基础设施

1. 创建项目目录结构
2. 初始化Go模块 (go mod init)
3. 初始化前端项目 (npm create vite)
4. 配置TailwindCSS
5. 创建docker-compose.yml（PostgreSQL + Redis）
6. 创建环境配置文件

### 第二阶段：后端核心功能

1. 配置管理模块（读取环境变量）
2. 数据库连接与迁移
3. Redis连接
4. 用户模型与认证服务
   - 密码哈希
   - JWT生成与验证
5. 认证Handler与中间件
6. 产品CRUD功能
7. 验证码CRUD功能
8. RSA加解密服务
9. 安全API（验证接口）

### 第三阶段：前端开发

1. 配置路由（Vue Router）
2. 配置状态管理（Pinia）
3. 实现登录页面
4. 实现Dashboard布局
5. 实现产品管理页面
6. 实现验证码管理页面
7. API请求封装
8. RSA加密客户端实现

### 第四阶段：集成与测试

1. 配置CORS
2. Dockerfile编写
3. Docker Compose完整配置
4. 本地集成测试
5. 功能验证

***

## RSA加密方案

### 加密流程

1. 服务端生成RSA密钥对（启动时）
2. 客户端通过 `/api/security/public-key` 获取公钥
3. 客户端使用公钥加密请求数据
4. 服务端使用私钥解密并处理

### 请求格式

```json
{
  "encrypted_data": "Base64编码的RSA加密数据"
}
```

### 验证请求解密后的数据格式

```json
{
  "product_id": "uuid",
  "code": "验证码",
  "hwid": "硬件ID"
}
```

### 验证逻辑

1. 解密请求获取 product\_id、code、hwid
2. 查询验证码记录
3. 检查验证码状态（是否已使用/禁用）
4. **白名单判断**：
   - 如果 `is_whitelist = true`：跳过HWID验证，直接通过
   - 如果 `is_whitelist = false`：
     - 首次使用：绑定HWID
     - 后续使用：验证HWID是否匹配
5. 返回验证结果

***

## Docker Compose服务

```yaml
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: nextmedia
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  backend:
    build: ./backend
    ports:
      - "8080:8080"
    depends_on:
      - postgres
      - redis
    environment:
      - DATABASE_URL=postgres://admin:password@postgres:5432/nextmedia
      - REDIS_URL=redis://redis:6379
      - JWT_SECRET=your-jwt-secret
      - RSA_PRIVATE_KEY_PATH=/app/keys/private.pem
      - RSA_PUBLIC_KEY_PATH=/app/keys/public.pem

  frontend:
    build: ./frontend
    ports:
      - "3000:80"
    depends_on:
      - backend

volumes:
  postgres_data:
```

***

## 依赖库

### Go后端

- `github.com/gin-gonic/gin` - Web框架
- `github.com/lib/pq` - PostgreSQL驱动
- `github.com/redis/go-redis/v9` - Redis客户端
- `github.com/golang-jwt/jwt/v5` - JWT处理
- `golang.org/x/crypto` - 密码哈希
- `github.com/google/uuid` - UUID生成
- `github.com/joho/godotenv` - 环境变量

### 前端

- `vue` - Vue3
- `vue-router` - 路由
- `pinia` - 状态管理
- `axios` - HTTP请求
- `jsencrypt` - RSA加密
- `tailwindcss` - CSS框架
- `@heroicons/vue` - 图标

***

## 开发顺序

1. **初始化项目结构** - 创建目录、初始化模块
2. **配置Docker环境** - PostgreSQL + Redis容器
3. **后端基础框架** - 配置、数据库连接、中间件
4. **认证系统** - 用户登录、JWT
5. **产品管理** - CRUD接口
6. **验证码管理** - 生成、管理、导出
7. **RSA安全API** - 加解密、验证接口
8. **前端框架** - Vue3 + TailwindCSS配置
9. **前端页面** - 登录、产品、验证码管理
10. **集成测试** - Docker Compose完整测试


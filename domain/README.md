# Domain Layer Structure

## 标准领域结构

每个业务领域都应该遵循以下标准结构：

```
domain/
├── {domain_name}/
│   ├── model/                    # 业务模型
│   │   └── {domain_name}.go     # 领域核心模型
│   ├── repository/               # 仓储接口
│   │   └── {domain_name}_repository.go
│   └── service/                  # 业务服务
│       └── {domain_name}_service.go
```

## 当前领域

### User领域 ✅
- ✅ model/user.go
- ✅ repository/user_repository.go  
- ✅ service/user_service.go

### Auth领域 ✅
- ✅ model/auth.go
- ✅ repository/auth_repository.go
- ✅ service/auth_service.go

## 共享组件

### Mapper (移动到shared层) ✅
- ✅ shared/mapper/user_mapper.go

## 领域职责

### User领域
- 用户信息管理
- 用户CRUD操作
- 用户状态管理

### Auth领域  
- 认证授权逻辑
- Token管理
- 登录尝试记录
- 密码重置

## 依赖关系

```
User Service → User Repository → User Model
Auth Service → Auth Repository → Auth Model
Auth Service → User Repository (获取用户信息)
```

## 扩展新领域

当需要添加新领域时，请遵循以下步骤：

1. 在`domain/`下创建新领域目录
2. 创建标准的三个子目录：`model/`、`repository/`、`service/`
3. 在`model/`中定义业务模型
4. 在`repository/`中定义仓储接口
5. 在`service/`中实现业务逻辑
6. 在`data/repository/`中实现具体的仓储实现
7. 在`shared/mapper/`中添加数据映射器
8. 更新相关的导入路径

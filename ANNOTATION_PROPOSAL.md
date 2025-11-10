# Annotation Proposal untuk User Module

Berdasarkan analisa project `examples/complex_scan/sample/modules/user`, berikut adalah proposal annotation yang akan **mengurangi boilerplate** dan **meningkatkan DX**.

---

## 🎯 Pain Points yang Diselesaikan

### Current Problems:
1. ❌ Manual registration di `register.go` - repetitive & error-prone
2. ❌ Factory functions boilerplate - semua punya pattern yang sama
3. ❌ Interface implementation check manual
4. ❌ Dependency declaration tidak dekat dengan code yang pakai
5. ❌ Routing configuration terpisah dari handler
6. ❌ DTO validation tags manual & verbose

---

## 💡 Proposed Annotations

### **1. Entity & Repository Layer**

#### **Before (Current):**
```go
// domain/entity.go
type User struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Status string `json:"status"`
	RoleID int    `json:"role_id"`
}

// domain/service.go
type UserRepository interface {
	GetByID(id int) (*User, error)
	GetByEmail(email string) (*User, error)
	List() ([]*User, error)
	Create(user *User) (*User, error)
	Update(user *User) (*User, error)
	Delete(id int) error
}

// infrastructure/repository/user_repository.go
type UserRepositoryImpl struct {
	mu      sync.RWMutex
	users   map[int]*User
	nextID  int
	byEmail map[string]*User
}

func UserRepositoryFactory(deps map[string]any, config map[string]any) any {
	return NewUserRepository()
}
```

#### **After (With Annotations):**
```go
// domain/entity.go
// @Entity(table="users", cache="5m")
// @Index(fields="email", unique="true")
// @Index(fields="status")
type User struct {
	// @PrimaryKey
	// @AutoIncrement
	ID int `json:"id"`
	
	// @Column(type="varchar", size="100")
	// @Validate(required="true", min="3", max="100")
	Name string `json:"name"`
	
	// @Column(type="varchar", size="255")
	// @Validate(required="true", email="true")
	// @Unique
	Email string `json:"email"`
	
	// @Column(type="varchar", size="20", default="active")
	// @Enum(values="active,suspended,deleted")
	Status string `json:"status"`
	
	// @ForeignKey(table="roles", field="id")
	RoleID int `json:"role_id"`
}

// domain/service.go
// @Repository(entity="User")
// @Generate(crud="true", cache="true")
type UserRepository interface {
	GetByID(id int) (*User, error)
	GetByEmail(email string) (*User, error)
	List() ([]*User, error)
	Create(user *User) (*User, error)
	Update(user *User) (*User, error)
	Delete(id int) error
}

// infrastructure/repository/user_repository.go
// @Implements(interface="UserRepository")
// @Service(name="user-repository", scope="singleton")
// @Storage(type="memory", seed="true")
type UserRepositoryImpl struct {
	mu      sync.RWMutex
	users   map[int]*User
	nextID  int
	byEmail map[string]*User
}

// ✅ Factory function AUTO-GENERATED!
```

**Generated Code:**
```go
// AUTO-GENERATED: user_repository.factory.gen.go
func UserRepositoryFactory(deps map[string]any, config map[string]any) any {
	return NewUserRepository()
}
```

---

### **2. Service Layer**

#### **Before:**
```go
// application/user_service.go
type UserServiceImpl struct {
	UserRepo *service.Cached[domain.UserRepository]
}

func UserServiceFactory(deps map[string]any, config map[string]any) any {
	return &UserServiceImpl{
		UserRepo: service.Cast[domain.UserRepository](deps["user-repository"]),
	}
}

func (s *UserServiceImpl) GetByID(p *domain.GetUserRequest) (*domain.User, error) {
	return s.UserRepo.MustGet().GetByID(p.ID)
}

// ... more methods
```

#### **After:**
```go
// application/user_service.go
// @Service(name="user-service", scope="singleton")
// @DependsOn(services="user-repository")
// @Remote(enabled="true")
// @Router(prefix="/api/users", middlewares="recovery,request-logger,auth")
type UserServiceImpl struct {
	// @Inject(service="user-repository", cached="true")
	UserRepo *service.Cached[domain.UserRepository]
}

// @Route(method="GET", path="/{id}")
// @Cache(ttl="5m", key="user:{id}")
func (s *UserServiceImpl) GetByID(p *domain.GetUserRequest) (*domain.User, error) {
	return s.UserRepo.MustGet().GetByID(p.ID)
}

// @Route(method="POST", path="/")
// @Transaction
// @Validate
func (s *UserServiceImpl) Create(p *domain.CreateUserRequest) (*domain.User, error) {
	u := &domain.User{
		Name:   p.Name,
		Email:  p.Email,
		RoleID: p.RoleID,
		Status: "active",
	}
	return s.UserRepo.MustGet().Create(u)
}

// @Route(method="POST", path="/{id}/suspend")
// @RequireRole(roles="admin")
func (s *UserServiceImpl) Suspend(p *domain.SuspendUserRequest) error {
	// ... implementation
}

// ✅ Factory AUTO-GENERATED!
// ✅ Remote client AUTO-GENERATED!
// ✅ Router registration AUTO-GENERATED!
```

**Generated Code:**
```go
// AUTO-GENERATED: user_service.factory.gen.go
func UserServiceFactory(deps map[string]any, config map[string]any) any {
	return &UserServiceImpl{
		UserRepo: service.Cast[domain.UserRepository](deps["user-repository"]),
	}
}

// AUTO-GENERATED: user_service.remote.gen.go
func UserServiceRemoteFactory(deps, config map[string]any) any {
	proxyService := config["remote"].(*proxy.Service)
	return NewUserServiceRemote(proxyService)
}

// AUTO-GENERATED: user_service.router.gen.go
func RegisterUserServiceRoutes(router *Router, svc *UserServiceImpl) {
	router.GET("/api/users/{id}", withCache("5m", svc.GetByID))
	router.POST("/api/users", withValidation(svc.Create))
	router.POST("/api/users/{id}/suspend", withAuth("admin", svc.Suspend))
	// ...
}
```

---

### **3. DTO Layer**

#### **Before:**
```go
// domain/dto.go
type GetUserRequest struct {
	ID int `path:"id" validate:"required"`
}

type CreateUserRequest struct {
	Name   string `json:"name" validate:"required"`
	Email  string `json:"email" validate:"required,email"`
	RoleID int    `json:"role_id" validate:"required"`
}

type UpdateUserRequest struct {
	ID     int    `path:"id" validate:"required"`
	Name   string `json:"name" validate:"required"`
	Email  string `json:"email" validate:"required,email"`
	RoleID int    `json:"role_id" validate:"required"`
}
```

#### **After:**
```go
// domain/dto.go
// @DTO(type="request")
// @Generate(builder="true", validator="true")
type GetUserRequest struct {
	// @PathParam
	// @Validate(required="true", min="1")
	ID int `json:"id"`
}

// @DTO(type="request")
// @Generate(builder="true", validator="true", mock="true")
type CreateUserRequest struct {
	// @Validate(required="true", min="3", max="100")
	Name string `json:"name"`
	
	// @Validate(required="true", email="true")
	Email string `json:"email"`
	
	// @Validate(required="true", min="1")
	RoleID int `json:"role_id"`
}

// ✅ Validator AUTO-GENERATED!
// ✅ Builder pattern AUTO-GENERATED!
// ✅ Mock data generator AUTO-GENERATED!
```

**Generated Code:**
```go
// AUTO-GENERATED: dto.validator.gen.go
func (r *CreateUserRequest) Validate() error {
	if r.Name == "" {
		return errors.New("name is required")
	}
	if len(r.Name) < 3 || len(r.Name) > 100 {
		return errors.New("name must be between 3 and 100 characters")
	}
	if r.Email == "" {
		return errors.New("email is required")
	}
	if !isValidEmail(r.Email) {
		return errors.New("email is invalid")
	}
	if r.RoleID < 1 {
		return errors.New("role_id must be at least 1")
	}
	return nil
}

// AUTO-GENERATED: dto.builder.gen.go
type CreateUserRequestBuilder struct {
	req CreateUserRequest
}

func NewCreateUserRequest() *CreateUserRequestBuilder {
	return &CreateUserRequestBuilder{}
}

func (b *CreateUserRequestBuilder) Name(name string) *CreateUserRequestBuilder {
	b.req.Name = name
	return b
}

func (b *CreateUserRequestBuilder) Email(email string) *CreateUserRequestBuilder {
	b.req.Email = email
	return b
}

func (b *CreateUserRequestBuilder) RoleID(roleID int) *CreateUserRequestBuilder {
	b.req.RoleID = roleID
	return b
}

func (b *CreateUserRequestBuilder) Build() (*CreateUserRequest, error) {
	if err := b.req.Validate(); err != nil {
		return nil, err
	}
	return &b.req, nil
}
```

---

### **4. Module Registration**

#### **Before:**
```go
// register.go - MANUAL & ERROR-PRONE
package user

func Register() {
	// Register repository
	lokstra_registry.RegisterServiceType("user-repository-factory",
		repository.UserRepositoryFactory, nil)

	// Register service
	lokstra_registry.RegisterServiceType("user-service-factory",
		application.UserServiceFactory,
		UserServiceRemoteFactory,
		deploy.WithRouter(&deploy.ServiceTypeRouter{
			PathPrefix:  "/api",
			Middlewares: []string{"recovery", "request-logger"},
			CustomRoutes: map[string]string{
				"Suspend":  "POST /user/{id}/suspend",
				"Activate": "POST /user/{id}/activate",
			},
		}),
	)

	lokstra_registry.RegisterLazyService("user-repository", "user-repository-factory", nil)
	lokstra_registry.RegisterLazyService("user-service", "user-service-factory", map[string]any{
		"depends-on": []string{"user-repository"},
	})
}
```

#### **After:**
```go
// register.go - AUTO-GENERATED from annotations!
// ✅ NO MANUAL CODE NEEDED!

// Atau simplified version:
// @Module(name="user", version="1.0.0")
package user

// ✅ Registration code AUTO-GENERATED from annotations in:
//    - domain/entity.go
//    - domain/service.go
//    - application/user_service.go
//    - infrastructure/repository/user_repository.go
```

**Generated Code:**
```go
// AUTO-GENERATED: register.gen.go
package user

import (
	"github.com/primadi/lokstra/core/deploy"
	"github.com/primadi/lokstra/lokstra_registry"
	"github.com/primadi/lokstra-annotation/examples/complex_scan/sample/modules/user/application"
	"github.com/primadi/lokstra-annotation/examples/complex_scan/sample/modules/user/infrastructure/repository"
)

func Register() {
	// Auto-generated from @Service annotations
	lokstra_registry.RegisterServiceType("user-repository-factory",
		repository.UserRepositoryFactory, nil)

	lokstra_registry.RegisterServiceType("user-service-factory",
		application.UserServiceFactory,
		application.UserServiceRemoteFactory,
		deploy.WithRouter(&deploy.ServiceTypeRouter{
			PathPrefix:  "/api/users",
			Middlewares: []string{"recovery", "request-logger", "auth"},
			CustomRoutes: map[string]string{
				"GetByID":  "GET /{id}",
				"Create":   "POST /",
				"Suspend":  "POST /{id}/suspend",
				"Activate": "POST /{id}/activate",
			},
		}),
	)

	lokstra_registry.RegisterLazyService("user-repository", "user-repository-factory", nil)
	lokstra_registry.RegisterLazyService("user-service", "user-service-factory", map[string]any{
		"depends-on": []string{"user-repository"},
	})
}
```

---

## 📊 Comparison: Before vs After

| Aspect | Before | After | Benefit |
|--------|--------|-------|---------|
| **Registration** | ~40 lines manual | 1 annotation | ✅ 97% reduction |
| **Factory Functions** | ~10 lines each | Auto-generated | ✅ No boilerplate |
| **Routing Config** | Separate config | Inline with method | ✅ Co-location |
| **Validation** | Manual if-else | Auto-generated | ✅ Type-safe |
| **Dependencies** | In factory | In struct | ✅ Declarative |
| **Remote Client** | Manual implementation | Auto-generated | ✅ DRY |
| **Builder Pattern** | Manual if needed | Auto-generated | ✅ Free |

---

## 🎨 Full Example: Annotated User Module

```go
// domain/entity.go
// @Entity(table="users", cache="5m")
// @Index(fields="email", unique="true")
type User struct {
	// @PrimaryKey @AutoIncrement
	ID int `json:"id"`
	
	// @Validate(required="true", min="3")
	Name string `json:"name"`
	
	// @Validate(required="true", email="true") @Unique
	Email string `json:"email"`
	
	// @Enum(values="active,suspended,deleted")
	Status string `json:"status"`
	
	// @ForeignKey(table="roles")
	RoleID int `json:"role_id"`
}

// domain/service.go
// @Repository(entity="User")
type UserRepository interface {
	GetByID(id int) (*User, error)
	// ... methods
}

// application/user_service.go
// @Service(name="user-service")
// @DependsOn(services="user-repository")
// @Router(prefix="/api/users", middlewares="auth")
// @Remote(enabled="true")
type UserServiceImpl struct {
	// @Inject(service="user-repository", cached="true")
	UserRepo *service.Cached[domain.UserRepository]
}

// @Route(method="GET", path="/{id}")
// @Cache(ttl="5m")
func (s *UserServiceImpl) GetByID(p *domain.GetUserRequest) (*domain.User, error) {
	return s.UserRepo.MustGet().GetByID(p.ID)
}

// @Route(method="POST", path="/")
// @Transaction @Validate
func (s *UserServiceImpl) Create(p *domain.CreateUserRequest) (*domain.User, error) {
	// ... implementation
}

// infrastructure/repository/user_repository.go
// @Implements(interface="UserRepository")
// @Service(name="user-repository")
// @Storage(type="memory")
type UserRepositoryImpl struct {
	mu      sync.RWMutex
	users   map[int]*User
	nextID  int
	byEmail map[string]*User
}
```

---

## 🚀 What Gets Auto-Generated

From the annotations above, generator akan menghasilkan:

1. ✅ **Factory functions** untuk semua services
2. ✅ **Remote client** untuk services dengan `@Remote`
3. ✅ **Router registration** dengan routing rules
4. ✅ **Validation functions** untuk semua DTOs
5. ✅ **Builder patterns** untuk complex DTOs
6. ✅ **Module registration** code (`register.gen.go`)
7. ✅ **CRUD methods** untuk repositories
8. ✅ **Mock implementations** untuk testing
9. ✅ **OpenAPI/Swagger** documentation
10. ✅ **Migration scripts** untuk database

---

## 💭 Discussion Points

1. **Annotation Granularity** - Apakah terlalu banyak annotation? Mana yang essential?
2. **Generation Strategy** - Full generation vs partial helpers?
3. **Override Mechanism** - Bagaimana kalau user mau custom logic?
4. **Testing** - Generate test helpers/mocks?
5. **Documentation** - Auto-generate API docs dari annotations?
6. **Migration** - Generate database migrations?

---

## ✨ Next Steps

Jika kamu setuju dengan direction ini, kita bisa:

1. **Prioritize annotations** - Mana yang paling impactful?
2. **Define syntax** - Finalize annotation format
3. **Build generators** - Implement code generators
4. **Create example** - Full working example dengan before/after
5. **Document patterns** - Best practices guide

Bagaimana menurutmu? Ada annotation yang mau ditambah/dikurangi? 🤔

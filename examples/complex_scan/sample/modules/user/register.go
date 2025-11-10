package user

import (
	_ "github.com/primadi/lokstra-annotation/examples/complex_scan/sample/modules/user/application" // Auto-register via init()
	"github.com/primadi/lokstra-annotation/examples/complex_scan/sample/modules/user/infrastructure/repository"
	"github.com/primadi/lokstra/lokstra_registry"
)

func Register() {
	lokstra_registry.RegisterServiceType("user-repository-factory",
		repository.UserRepositoryFactory, nil)
	lokstra_registry.RegisterLazyService("user-repository", "user-repository-factory", nil)
}

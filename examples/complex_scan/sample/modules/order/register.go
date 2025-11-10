package order

import (
	_ "github.com/primadi/lokstra-annotation/examples/complex_scan/sample/modules/order/application" // Auto-register via init()
	"github.com/primadi/lokstra-annotation/examples/complex_scan/sample/modules/order/infrastructure/repository"
	"github.com/primadi/lokstra/lokstra_registry"
)

// Register registers all order module service types
// This is owned by the module and defines intrinsic routing behavior
func Register() {
	// Register order repository (infrastructure - local only)
	lokstra_registry.RegisterServiceType("order-repository-factory",
		repository.OrderRepositoryFactory, nil)

	lokstra_registry.RegisterLazyService("order-repository", "order-repository-factory", nil)
}

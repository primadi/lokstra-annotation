// @API(version="v1")
package sample

// @Contract(name="storage")
type Storage interface {
	// @Operation(name="store")
	Save(key string, value []byte) error

	// @Operation(name="retrieve")
	Load(key string) ([]byte, error)

	// @Operation(name="delete")
	Delete(key string) error
}

// @Provider(name="cache_service")
type CacheProvider interface {
	// @Async
	Set(key string, value interface{}) error

	// @Async
	Get(key string) (interface{}, error)
}

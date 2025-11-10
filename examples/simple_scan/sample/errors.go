package sample

// This file contains intentional errors to test validation

// @Service(name="wrong")
// ERROR: Service should be on struct, not on func
func WrongServicePlacement() {}

// @Handler(path="/test")
// ERROR: Handler should be on func, not on struct
type WrongHandlerPlacement struct{}

// @Column(name="test")
// ERROR: Column should be on field, not on interface
type WrongColumnPlacement interface{}

type ErrorExample struct {
	// @Handler(path="/wrong")
	// ERROR: Handler should be on func, not on field
	WrongField string
}

// @Entity(table="wrong")
// ERROR: Entity should be on struct, not on method
func (e *ErrorExample) WrongMethod() {}

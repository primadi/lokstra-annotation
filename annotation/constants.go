package annotation

type TargetType int

const (
	TargetUnknown TargetType = iota
	TargetFile
	TargetStruct
	TargetField
	TargetFunc
	TargetMethod
	TargetInterface
)

func (t TargetType) String() string {
	switch t {
	case TargetFile:
		return "file"
	case TargetStruct:
		return "struct"
	case TargetField:
		return "field"
	case TargetFunc:
		return "func"
	case TargetMethod:
		return "method"
	case TargetInterface:
		return "interface"
	default:
		return "unknown"
	}
}

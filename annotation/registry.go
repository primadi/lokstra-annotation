package annotation

var registered = map[string]TargetType{}

func Register(name string, target TargetType) {
	registered[name] = target
}

func Registered() map[string]TargetType {
	return registered
}

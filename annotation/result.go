package annotation

type Annotation struct {
	Name       string
	Args       map[string]any
	TargetType TargetType
	TargetName string
	File       string
	Line       int
}

type AnnotationError struct {
	Annotation Annotation
	Message    string
}

func (e AnnotationError) Error() string {
	return e.Message
}

type ProcessResult struct {
	Added    []Annotation
	Updated  []Annotation
	Deleted  []string
	Skipped  int
	Errors   []AnnotationError
	Checksum string
}

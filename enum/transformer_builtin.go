package enum

var DefaultTransformers = map[string]Transformer{
	"regex": transformRegex,
}

func transformRegex(ctx TransformContext) (map[string]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

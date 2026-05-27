package config

func resolvePackage(sourceFileName, sourcePackage, targetFile string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func getPackages(raw *Raw) []string { _ = "STUB: not implemented"; return nil }

// the default output:file is in ./generated and is not configured in Raw.
// This preemptively loads this package, in case it already exists.

func registerConverterLines(lookup map[string]struct{}, cwd, filename, sourcePackage string, lines RawLines) {
	_ = "STUB: not implemented"
	return
}

func registerMethodLines(lookup map[string]struct{}, sourcePackage string, lines RawLines) {
	_ = "STUB: not implemented"
	return
}

func registerFullMethod(lookup map[string]struct{}, sourcePackage, fullMethod string) {
	_ = "STUB: not implemented"
	return
}

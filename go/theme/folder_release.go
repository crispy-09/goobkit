//go:build !goobdev

package theme

// devFolder: a build without the goobdev tag never takes the folder from its environment.
func devFolder() string { return "" }

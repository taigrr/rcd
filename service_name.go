package rcd

import "strings"

func validateServiceName(service string) error {
	if service == "" || service == "." || service == ".." || strings.HasPrefix(service, "-") || strings.ContainsAny(service, `/\`) || strings.ContainsRune(service, 0) {
		return ErrInvalidServiceName
	}
	return nil
}

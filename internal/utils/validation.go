package validation

import (
	"errors"
	"strings"
)

func CheckInput(input string) error {
	if strings.Contains(input, ",") {
		return errors.New("key or value cannot contain delimiter: ,")
	}
	return nil
}

package fault

import (
	"errors"
	"fmt"
)

var (
	ErrExpired = errors.New("expired")
	ErrDenied  = errors.New("denied")
)

func Classify(err error) string {
	if err == nil {
		return "ok"
	}
	if err == ErrExpired {
		return "expired"
	}
	if err == ErrDenied {
		return "denied"
	}
	return "unknown"
}

func Annotate(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}

//go:build !windows

package main

import (
	"fmt"

	"golang.org/x/term"
)

func readSecret(prompt string, descriptor uintptr) (string, error) {
	fmt.Print(prompt)
	value, err := term.ReadPassword(int(descriptor))
	fmt.Println()
	return string(value), err
}

package greetings

import (
	"regexp"
	"testing"
)

func TestEmptyHello(t *testing.T) {
	name := ""
	_, err := Hello(name)

	if err == nil {
		t.Fatalf(`Hello ("") results to error!`)
	}
}

func TestHello(t *testing.T) {
	name := "John"
	message, err := Hello(name)
	pattern := regexp.MustCompile(`\b` + name + `\b`)

	if !pattern.MatchString(message) || err != nil {
		t.Fatalf(`Hello("John") => %q, Where pattern is %#q`, message, pattern)
	}
}

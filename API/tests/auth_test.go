package tests

import (
	"h3-travel/utils"
	"testing"
)

func TestLuhnValid(t *testing.T) {
	if !utils.ValidateLuhn("4242424242424242") {
		t.Fatal("should be valid")
	}
}

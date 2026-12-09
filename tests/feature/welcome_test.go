package feature_test

import (
	"testing"

	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("auth/login")
}

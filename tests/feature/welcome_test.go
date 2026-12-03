package feature_test

import (
	"testing"

	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/dashboard").AssertRedirect("/login")
	client.GetJSON("/trainers").AssertUnauthorized()
}

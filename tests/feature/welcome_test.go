package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("name", "T'Nyk")
}

func TestTheRulebookIsServed(t *testing.T) {
	client := tests.New(t)

	client.Get("/rulebook.html").AssertOK().AssertSee("rulebook-search")
}

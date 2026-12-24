package live

// White-box tests for failureKind's fallback Kind and for how a poll reply
// reads its numbers. Living in package live, not live_test, is what gives
// this file direct access to the unexported functions -- poll_test.go's
// fakeGetter only ever returns *failure.Failure (see its fail branch) and
// entities built by hand with float64 numbers, so neither the fallback
// branch nor a number as it comes off the wire is reachable through that
// harness.

import (
	"errors"
	"testing"
	"time"

	"git.buetow.org/restforge/cli/internal/failure"
	"git.buetow.org/restforge/cli/internal/siren"
)

// TestNumbersOffTheWire checks the two numbers a poll reply is read for. A
// budget that goes unrecognised fails quietly, as the default budget, and a
// job id must not match one that differs only in a digit float64 would drop.
func TestNumbersOffTheWire(t *testing.T) {
	reply, err := siren.ParseDocument([]byte(`{"properties":{"id":9007199254740993,"staleAfterSeconds":120}}`))
	if err != nil {
		t.Fatalf("ParseDocument() error = %v", err)
	}
	other, err := siren.ParseDocument([]byte(`{"properties":{"id":9007199254740992}}`))
	if err != nil {
		t.Fatalf("ParseDocument() error = %v", err)
	}

	if got, want := budgetFor(reply), 120*time.Second+BudgetBuffer; got == nil || *got != want {
		t.Errorf("budgetFor() = %v, want %v", got, want)
	}
	w := &watch{id: reply.Properties["id"]}
	if !relevant(w, reply) || relevant(w, other) {
		t.Errorf("relevant() = %v for the same id and %v for another, want true and false", relevant(w, reply), relevant(w, other))
	}
}

// TestFailureKindFallsBackToTheSharedKind checks that a plain,
// non-*failure.Failure error comes out named after Kind: Config -- the
// fallback failure.From's doc comment documents as the one shared,
// conscious choice for action, nav and live's identical defensive case
// (a hand-rolled test double behind httpGetter returning some other error
// type), rather than each package silently picking its own.
func TestFailureKindFallsBackToTheSharedKind(t *testing.T) {
	if got, want := failureKind(errors.New("boom")), failure.Config.String(); got != want {
		t.Errorf("failureKind(plain error) = %q, want %q", got, want)
	}
}

// TestFailureKindReadsAnActualFailuresKind is the non-fallback case: an
// actual *failure.Failure's own Kind passes through unchanged.
func TestFailureKindReadsAnActualFailuresKind(t *testing.T) {
	err := &failure.Failure{Kind: failure.Unreachable, Message: "no answer"}
	if got, want := failureKind(err), "unreachable"; got != want {
		t.Errorf("failureKind(*Failure) = %q, want %q", got, want)
	}
}

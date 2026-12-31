package guard

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// Only this test binary, with exactly the review arguments, can report open.
func fakeReview() {
	exe, err := os.Executable()
	if err != nil || !slices.Equal(os.Args, []string{exe, "guard", "review", "--from-app"}) {
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "private text")
	switch word := os.Getenv("MCPSTET_TEST_REVIEW"); word {
	case "silent":
	case "flood":
		fmt.Print(strings.Repeat("x", 1<<20))
	case "empty":
		return
	default:
		fmt.Println(word)
	}
	io.Copy(io.Discard, os.Stdin)
}

func TestReviewStartsOnlyItselfWithFixedArguments(t *testing.T) {
	t.Setenv("MCPSTET_TEST_REVIEW", "open")
	r, err := StartReview()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	got, done := r.Await(ctx)
	if got != "open" {
		t.Fatal(got)
	}
	select {
	case <-done:
		t.Fatal("review ended before the session")
	default:
	}
	cancel()
	waitForReview(t, done)
}

func TestReviewChildOutput(t *testing.T) {
	for _, input := range []string{"nothing", "failed", "silent", "empty", "open http://localhost/key", "flood"} {
		t.Run(input, func(t *testing.T) {
			t.Setenv("MCPSTET_TEST_REVIEW", input)
			r, err := StartReview()
			if err != nil {
				t.Fatal(err)
			}
			delay := 10 * time.Second
			if input == "silent" {
				delay = 100 * time.Millisecond
			}
			got, done := r.await(t.Context(), delay)
			want := "failed"
			if input == "nothing" {
				want = input
			}
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
			waitForReview(t, done)
		})
	}
}

func waitForReview(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("review did not end")
	}
}

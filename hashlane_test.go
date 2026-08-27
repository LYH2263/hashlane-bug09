package hashlane_test

import (
	"testing"

	"github.com/LYH2263/go-hashlane"
)

func newEngine(t *testing.T) *hashlane.Engine {
	e, err := hashlane.New(hashlane.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

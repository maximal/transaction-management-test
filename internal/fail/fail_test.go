package fail

import (
	"errors"
	"log"
	"os"
	"testing"
)

// Set up a test logger
func TestFailOnError(t *testing.T) {
	// Capture the log output
	var logOutput []string
	log.SetOutput(os.Stdout)

	// Test case when error is nil
	t.Run("no error", func(t *testing.T) {
		defer func() {
			if recover() != nil {
				t.Error("Expected no panic on nil error")
			}
		}()
		FailOnError(nil, "This should not panic")
	})

	// Test case when error is not nil
	t.Run("with error", func(t *testing.T) {
		errMessage := "this is an error"

		defer func() {
			if r := recover(); r == nil {
				t.Error("Expected panic on non-nil error")
			} else {
				logOutput = append(logOutput, r.(string))
			}
		}()
		FailOnError(errors.New(errMessage), "Panic occurred")
	})

	// Check if the message is logged correctly
	if len(logOutput) > 0 {
		t.Logf("Captured log: %v", logOutput)
	}
}

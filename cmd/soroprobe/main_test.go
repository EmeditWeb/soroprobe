package main

import (
	"strings"
	"testing"
)

func TestCheckFailedErrorError(t *testing.T) {
	longMessage := strings.Repeat("x", 1024)
	tests := []struct {
		name string
		msg  string
		want string
	}{
		{name: "empty message", msg: "", want: ""},
		{name: "special characters and newlines", msg: "check failed:\ncontract\t\u2603", want: "check failed:\ncontract\t\u2603"},
		{name: "long message", msg: longMessage, want: longMessage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &checkFailedError{msg: tt.msg}
			if got := err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

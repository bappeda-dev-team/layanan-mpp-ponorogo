package entity

import (
	"testing"
	"time"
)

func TestLoginPolicy(t *testing.T) {
	if LoginAttemptLimit != 3 || LoginCooldown != 5*time.Minute {
		t.Fatal("login policy changed")
	}
}

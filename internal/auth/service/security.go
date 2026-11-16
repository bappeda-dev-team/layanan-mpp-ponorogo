package service

import (
	"context"
	"time"
)

// SecurityStore holds transient authentication state. Account/session storage remains separate.
type SecurityStore interface {
	SaveCaptcha(context.Context, string, string, string, time.Time, time.Time) error
	ConsumeCaptcha(context.Context, string, string, string, time.Time) error
	BeginLogin(context.Context, string, time.Time) (LoginGuard, error)
}

// LoginGuard serializes login decisions for one IP/email pair across backend instances.
type LoginGuard interface {
	Failure(context.Context, time.Time) error
	Success(context.Context, time.Time) error
	Refund(context.Context) error
	Close(context.Context) error
}

package entity

import "time"

const LoginAttemptLimit = 3
const LoginCooldown = 5 * time.Minute

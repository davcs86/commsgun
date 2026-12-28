// Package constants holds every limit, duration and cap; no other package may hard-code one.
package constants

import "time"

const (
	MaxBodyBytes         = 262144
	MaxRecipients        = 10
	MaxAttempts          = 8
	BackoffBase          = 30 * time.Second
	BackoffMax           = time.Hour
	BackoffJitter        = 0.2
	MaxSendWindow        = 24 * time.Hour
	Retention            = 30 * 24 * time.Hour
	EnqueueMaxConcurrent = 32
	MaxQueueDepth        = 10000
	LeaseDuration        = 2 * time.Minute
	SendTimeout          = 15 * time.Second
	StatusTimeout        = 15 * time.Second
	WorkerTick           = time.Second
	DispatchBatch        = 4
	PollBatch            = 2
	WorkerFresh          = 30 * time.Second
	BacklogThreshold     = 15 * time.Minute
	SweepInterval        = time.Hour
	MonthlyQuotaPause    = 6 * time.Hour
	MinSecretLen         = 32
	IdempotencyKeyMaxLen = 200
	SubjectMaxLen        = 998
	SMSBodyMaxLen        = 1600
	AttemptMessageMaxLen = 300
	AdminPageSize        = 50
	SQLiteBusyTimeout    = 5 * time.Second
	RetryAfterBusy       = time.Second
	PingTimeout          = 2 * time.Second
	MinuteCounterMaxAge  = time.Hour
	DayCounterMaxAge     = 48 * time.Hour
	// ProviderDayCounterMaxAge outlives every calendar month: a provider's month usage is the sum of its days.
	ProviderDayCounterMaxAge = 32 * 24 * time.Hour
	// PinWindow is how long only the provider that may have accepted a message can send it again.
	PinWindow                = 5 * time.Minute
	ProviderDefaultPerMinute = 60
	ProviderIDBytes          = 4

	ReadHeaderTimeout = 5 * time.Second
	ReadTimeout       = 15 * time.Second
	WriteTimeout      = 30 * time.Second
	// ShutdownTimeout ends, with time to close what is left, within the 8 s the kit gives all that serve runs (CG-06).
	ShutdownTimeout   = 6 * time.Second
	HTTPClientTimeout = 20 * time.Second

	ProviderResponseMaxBytes = 64 << 10
	RateLimitDefaultPause    = time.Second
	RateLimitMaxPause        = time.Hour
	// MailgunRatePause is the pause after a Mailgun 420 or 429 that gives no time.
	MailgunRatePause = time.Minute
	// MailgunLogsWindow covers the last poll in PollSchedule.
	MailgunLogsWindow = 3 * 24 * time.Hour
	MailgunLogsLimit  = 50

	AdminDefaultRange   = time.Hour
	AdminMaxRange       = 31 * 24 * time.Hour
	AdminFilterMaxLen   = 200
	AdminFacetCap       = 200
	ProbeMaxBodyBytes   = 4 << 10
	AccountMaxBodyBytes = ProbeMaxBodyBytes

	// IdempotencySafetyMargin keeps every send inside the provider's 24 h idempotency memory.
	IdempotencySafetyMargin = 5 * time.Minute
	AuthPause               = 10 * time.Minute
	ReadPoolMax             = 4
	ProviderErrorNameMaxLen = 64

	Argon2MemoryKiB         = 19456
	Argon2Time              = 2
	Argon2Threads           = 1
	Argon2SaltBytes         = 16
	Argon2KeyBytes          = 32
	PasswordHashConcurrency = 1
	PasswordMinChars        = 16
	PasswordMaxBytes        = 1024

	UsernameMinLen          = 3
	UsernameMaxLen          = 32
	SessionTokenBytes       = 32
	SessionTTL              = 12 * time.Hour
	ReauthWindow            = 5 * time.Minute
	ReauthMaxFailures       = 5
	IdentitySubjectMaxBytes = 255

	SMTPMaxSessions        = 8
	SMTPReadTimeout        = 60 * time.Second
	SMTPMaxMessagesPerConn = 10

	// ImportPeakMaxBytes is 75% of the API's 128m, the most the one-time import may take (spec decision 25).
	ImportPeakMaxBytes = 96 << 20
)

// BucketStep maps a stats range up to MaxRange onto a series bucket; the last step has no bound.
type BucketStep struct{ MaxRange, Bucket time.Duration }

// BucketSteps is ordered by MaxRange; ranges beyond the last bound use BucketLast.
var BucketSteps = []BucketStep{
	{time.Hour, time.Minute},
	{6 * time.Hour, 5 * time.Minute},
	{24 * time.Hour, 15 * time.Minute},
	{7 * 24 * time.Hour, time.Hour},
	{14 * 24 * time.Hour, 6 * time.Hour},
}

const BucketLast = 24 * time.Hour

// PollSchedule lists bounce-poll offsets from sent_at; callers must not mutate it.
var PollSchedule = []time.Duration{
	time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour,
	12 * time.Hour, 24 * time.Hour, 48 * time.Hour,
}

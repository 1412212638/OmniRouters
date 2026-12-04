package common

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type StreamEndReason string

const (
	StreamEndReasonNone        StreamEndReason = ""
	StreamEndReasonDone        StreamEndReason = "done"
	StreamEndReasonTimeout     StreamEndReason = "timeout"
	StreamEndReasonClientGone  StreamEndReason = "client_gone"
	StreamEndReasonScannerErr  StreamEndReason = "scanner_error"
	StreamEndReasonHandlerStop StreamEndReason = "handler_stop"
	StreamEndReasonEOF         StreamEndReason = "eof"
	StreamEndReasonPanic       StreamEndReason = "panic"
	StreamEndReasonPingFail    StreamEndReason = "ping_fail"
)

// ResponseOutcome is the protocol-level result of one response, independent of
// how the transport ended. Adaptors mark it from the events they already parse.
type ResponseOutcome string

const (
	ResponseOutcomeUnknown    ResponseOutcome = ""
	ResponseOutcomeCompleted  ResponseOutcome = "completed"
	ResponseOutcomeFailed     ResponseOutcome = "failed"
	ResponseOutcomeIncomplete ResponseOutcome = "incomplete"
	ResponseOutcomeCancelled  ResponseOutcome = "cancelled"
)

const maxStreamErrorEntries = 20

type StreamErrorEntry struct {
	Message   string
	Timestamp time.Time
}

type StreamStatus struct {
	EndReason StreamEndReason
	EndError  error
	// UsagePresent records whether the relay produced a usage object for settlement.
	// It is diagnostic only and does not decide whether quota is charged.
	UsagePresent bool
	// UsageSource is one of missing, upstream_actual, or local_estimated.
	// It is diagnostic only until disconnect-drain settlement is enabled.
	UsageSource    string
	BillingSettled bool
	endOnce        sync.Once

	mu                             sync.Mutex
	Errors                         []StreamErrorEntry
	ErrorCount                     int
	downstream                     StreamDownstreamDiagnostics
	downstreamContextErrorRecorded bool

	response         ResponseOutcome
	errorCode        string
	errorType        string
	errorStatus      int
	incompleteReason string
	expectsTerminal  bool
}

// StreamOutcome holds classification facts only; upstream messages never
// enter it because they may contain credentials or request content.
type StreamOutcome struct {
	EndReason        StreamEndReason
	HasErrors        bool
	ExpectsTerminal  bool
	Response         ResponseOutcome
	ErrorCode        string
	ErrorType        string
	ErrorStatus      int
	IncompleteReason string
}

type StreamDownstreamDiagnostics struct {
	ContextDoneAt         time.Time
	FirstWriteErrorAt     time.Time
	FirstWriteError       error
	LastSuccessfulFlushAt time.Time
	RepeatedContextErrors int
}

func (d StreamDownstreamDiagnostics) InterruptedAt() time.Time {
	if d.ContextDoneAt.IsZero() || (!d.FirstWriteErrorAt.IsZero() && d.FirstWriteErrorAt.Before(d.ContextDoneAt)) {
		return d.FirstWriteErrorAt
	}
	return d.ContextDoneAt
}

func NewStreamStatus() *StreamStatus {
	return &StreamStatus{}
}

func (s *StreamStatus) SetEndReason(reason StreamEndReason, err error) {
	if s == nil {
		return
	}
	if reason == StreamEndReasonClientGone && (err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
		s.mu.Lock()
		s.observeContextDone(time.Now())
		s.mu.Unlock()
	}
	s.endOnce.Do(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.EndReason = reason
		s.EndError = err
	})
}

func (s *StreamStatus) RecordError(msg string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recordError(msg, time.Now())
}

func (s *StreamStatus) recordError(msg string, now time.Time) {
	s.ErrorCount++
	if len(s.Errors) < maxStreamErrorEntries {
		s.Errors = append(s.Errors, StreamErrorEntry{
			Message:   msg,
			Timestamp: now,
		})
	}
}

func (s *StreamStatus) observeContextDone(now time.Time) {
	if s.downstream.ContextDoneAt.IsZero() {
		s.downstream.ContextDoneAt = now
	}
}

// RecordDownstreamContextError keeps the first cancellation as a soft error so
// it still affects stream classification. Later attempts only add to its count.
func (s *StreamStatus) RecordDownstreamContextError(msg string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.observeContextDone(now)
	if s.downstreamContextErrorRecorded {
		s.downstream.RepeatedContextErrors++
		return false
	}
	s.downstreamContextErrorRecorded = true
	s.recordError(msg, now)
	return true
}

func (s *StreamStatus) RecordDownstreamWriteError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.downstream.FirstWriteError == nil {
		s.downstream.FirstWriteError = err
		s.downstream.FirstWriteErrorAt = time.Now()
	}
}

func (s *StreamStatus) RecordDownstreamFlush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.downstream.InterruptedAt().IsZero() {
		s.downstream.LastSuccessfulFlushAt = time.Now()
	}
}

func (s *StreamStatus) DownstreamSnapshot() StreamDownstreamDiagnostics {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.downstream
}

// RequireTerminal declares that the protocol always ends with an explicit
// terminal event, so a stream that ends without one was cut short.
func (s *StreamStatus) RequireTerminal() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expectsTerminal = true
}

// MarkCompleted, MarkIncomplete and MarkCancelled keep the first terminal seen;
// MarkFailed always wins because an error after completion is still a failure.
func (s *StreamStatus) MarkCompleted() {
	s.markTerminal(ResponseOutcomeCompleted, "")
}

func (s *StreamStatus) MarkIncomplete(reason string) {
	s.markTerminal(ResponseOutcomeIncomplete, reason)
}

func (s *StreamStatus) MarkCancelled() {
	s.markTerminal(ResponseOutcomeCancelled, "")
}

func (s *StreamStatus) markTerminal(outcome ResponseOutcome, incompleteReason string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.response != ResponseOutcomeUnknown {
		return
	}
	s.response = outcome
	s.incompleteReason = incompleteReason
}

// MarkFailed records a protocol failure. Empty details never erase details
// recorded earlier, so a bare error envelope keeps the structured error.
func (s *StreamStatus) MarkFailed(code, errorType string, status int) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.response = ResponseOutcomeFailed
	if code != "" {
		s.errorCode = code
	}
	if errorType != "" {
		s.errorType = errorType
	}
	if status != 0 {
		s.errorStatus = status
	}
}

func (s *StreamStatus) ResponseOutcome() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return string(s.response)
}

func (s *StreamStatus) ResponseFailed() bool {
	return s.ResponseOutcome() == string(ResponseOutcomeFailed)
}

// RequestSucceeded classifies success-limit accounting, independently of quota
// settlement. Legacy adapters without explicit terminal events retain their
// HTTP-success fallback, but errors and interrupted transports never count.
func (s *StreamStatus) RequestSucceeded() bool {
	outcome := s.OutcomeSnapshot()
	if outcome.HasErrors {
		return false
	}
	switch outcome.EndReason {
	case StreamEndReasonTimeout, StreamEndReasonClientGone, StreamEndReasonScannerErr,
		StreamEndReasonPanic, StreamEndReasonPingFail:
		return false
	}
	switch outcome.Response {
	case ResponseOutcomeFailed, ResponseOutcomeCancelled:
		return false
	case ResponseOutcomeIncomplete:
		// A configured output-token ceiling is a normal bounded generation.
		return outcome.IncompleteReason == "max_output_tokens" || outcome.IncompleteReason == "max_tokens"
	case ResponseOutcomeCompleted:
		return true
	default:
		return !outcome.ExpectsTerminal || outcome.EndReason == StreamEndReasonDone
	}
}

func (s *StreamStatus) OutcomeSnapshot() StreamOutcome {
	if s == nil {
		return StreamOutcome{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return StreamOutcome{
		EndReason:        s.EndReason,
		HasErrors:        s.ErrorCount > 0,
		ExpectsTerminal:  s.expectsTerminal,
		Response:         s.response,
		ErrorCode:        s.errorCode,
		ErrorType:        s.errorType,
		ErrorStatus:      s.errorStatus,
		IncompleteReason: s.incompleteReason,
	}
}

func (s *StreamStatus) HasErrors() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ErrorCount > 0
}

func (s *StreamStatus) TotalErrorCount() int {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ErrorCount
}

func (s *StreamStatus) IsNormalEnd() bool {
	if s == nil {
		return true
	}
	return s.EndReason == StreamEndReasonDone ||
		s.EndReason == StreamEndReasonEOF ||
		s.EndReason == StreamEndReasonHandlerStop
}

func (s *StreamStatus) Summary() string {
	if s == nil {
		return "StreamStatus<nil>"
	}
	b := &strings.Builder{}
	fmt.Fprintf(b, "reason=%s", s.EndReason)
	if s.EndError != nil {
		fmt.Fprintf(b, " end_error=%q", s.EndError.Error())
	}
	s.mu.Lock()
	if s.ErrorCount > 0 {
		fmt.Fprintf(b, " soft_errors=%d", s.ErrorCount)
	}
	if s.downstream.RepeatedContextErrors > 0 {
		fmt.Fprintf(b, " repeated_context_errors=%d", s.downstream.RepeatedContextErrors)
	}
	s.mu.Unlock()
	return b.String()
}

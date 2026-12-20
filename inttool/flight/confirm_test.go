package flight

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/session"
	"google.golang.org/genai"
)

// testContext is a minimal agent.Context backed by a real in-memory
// session. Methods the workflow engine invokes are overridden; everything
// else is promoted from StrictContextMock (which panics if unexpectedly
// called).
type testContext struct {
	*agent.StrictContextMock
	sess           session.Session
	invocationID   string
	branch         string
	isolationScope string
}

func newTestSession(t *testing.T) *testContext {
	t.Helper()
	svc := session.InMemoryService()
	sess, err := svc.Create(context.Background(), &session.CreateRequest{
		AppName:   "test-app",
		UserID:    "test-user",
		SessionID: "test-session",
		State:     map[string]any{},
	})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	return &testContext{
		StrictContextMock: &agent.StrictContextMock{Ctx: t.Context()},
		sess:              sess.Session,
		invocationID:      "test-invocation",
	}
}

func (c *testContext) Session() session.Session     { return c.sess }
func (c *testContext) State() session.State         { return c.sess.State() }
func (c *testContext) InvocationID() string         { return c.invocationID }
func (c *testContext) UserContent() *genai.Content  { return nil }
func (c *testContext) Path() string                 { return "" }
func (c *testContext) Branch() string               { return c.branch }
func (c *testContext) IsolationScope() string       { return c.isolationScope }
func (c *testContext) OutputForAncestors() []string { return nil }
func (c *testContext) WithICDelta(d *agent.InvocationContextDelta) agent.InvocationContext {
	if d == nil {
		return c
	}
	cp := *c
	if d.Branch != nil {
		cp.branch = *d.Branch
	}
	if d.IsolationScope != nil {
		cp.isolationScope = *d.IsolationScope
	}
	return &cp
}

func (c *testContext) WithDelta(d *agent.CommonContextDelta) agent.Context {
	if d == nil {
		return c
	}
	cp := *c
	if d.InvocationContextDelta != nil {
		if d.InvocationContextDelta.Branch != nil {
			cp.branch = *d.InvocationContextDelta.Branch
		}
		if d.InvocationContextDelta.IsolationScope != nil {
			cp.isolationScope = *d.InvocationContextDelta.IsolationScope
		}
	}
	return &cp
}

func (c *testContext) WithAgentCancel() (agent.Context, context.CancelFunc) {
	newCtx, cancel := context.WithCancel(c.StrictContextMock.Ctx)
	return &testContext{
		StrictContextMock: &agent.StrictContextMock{Ctx: newCtx},
		sess:              c.sess,
		invocationID:      c.invocationID,
		branch:            c.branch,
		isolationScope:    c.isolationScope,
	}, cancel
}

func (c *testContext) WithAgentTimeout(timeout time.Duration) (agent.Context, context.CancelFunc) {
	newCtx, cancel := context.WithTimeout(c.StrictContextMock.Ctx, timeout)
	return &testContext{
		StrictContextMock: &agent.StrictContextMock{Ctx: newCtx},
		sess:              c.sess,
		invocationID:      c.invocationID,
		branch:            c.branch,
		isolationScope:    c.isolationScope,
	}, cancel
}

func (c *testContext) WithAgentContext(ctx context.Context) agent.Context {
	return &testContext{
		StrictContextMock: &agent.StrictContextMock{Ctx: ctx},
		sess:              c.sess,
		invocationID:      c.invocationID,
		branch:            c.branch,
		isolationScope:    c.isolationScope,
	}
}

func eventOf(t *testing.T, ev any) *session.Event {
	t.Helper()
	e, ok := ev.(*session.Event)
	if !ok {
		t.Fatalf("event = %T, want *session.Event", ev)
	}
	return e
}

func TestRunBookingWorkflowSuccess(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0]

	args := confirmBookingArgs{
		FlightNumber:    sq102.FlightNumber,
		Passengers:      2,
		Names:           []string{"Alice Smith", "Bob Smith"},
		PassportNumbers: []string{"P12345678", "P87654321"},
		Date:            "2026-01-05",
		SpecialRequests: []string{"vegetarian meal", "wheelchair assistance"},
		Class:           "Business",
	}

	ctx := newTestSession(t)

	var seen []string
	resp, err := runBookingWorkflow(ctx, args, func(node string, st *bookingWorkflowState) {
		seen = append(seen, node)
	})
	if err != nil {
		t.Fatalf("runBookingWorkflow success error: %v", err)
	}

	var out bookingConfirmation
	if err := json.Unmarshal([]byte(resp), &out); err != nil {
		t.Fatalf("unmarshal confirmation response: %v", err)
	}
	if out.BookingStatus != "flight confirmed" {
		t.Errorf("booking_status = %q, want %q", out.BookingStatus, "flight confirmed")
	}
	codeRe := regexp.MustCompile(`^ADK-[A-Z0-9]{6}$`)
	if !codeRe.MatchString(out.ConfirmationCode) {
		t.Errorf("confirmation_code = %q, want format ADK-XXXXXX", out.ConfirmationCode)
	}
	if out.FlightNumber != sq102.FlightNumber {
		t.Errorf("flight_number = %q, want %q", out.FlightNumber, sq102.FlightNumber)
	}
	if out.Passengers != 2 {
		t.Errorf("passengers = %d, want 2", out.Passengers)
	}
	if !slicesEqual(out.SpecialRequests, args.SpecialRequests) {
		t.Errorf("special_requests = %q, want %q", out.SpecialRequests, args.SpecialRequests)
	}
	if out.Class != "Business" {
		t.Errorf("class = %q, want %q", out.Class, "Business")
	}

	order := []string{nodeValidate, nodeNoFlyCheck, nodeConfirm}
	if len(seen) != len(order) {
		t.Errorf("onNode called %d times, want %d: %v", len(seen), len(order), seen)
		return
	}
	for i := range order {
		if seen[i] != order[i] {
			t.Errorf("node order = %v, want %v", seen, order)
			break
		}
	}
}

func TestRunBookingWorkflowRejectsInvalid(t *testing.T) {
	flights := loadTestFlights(t)
	tests := []struct {
		name string
		args confirmBookingArgs
		want string
	}{
		{
			name: "empty flight number",
			args: confirmBookingArgs{FlightNumber: "", Passengers: 1},
			want: "rejected:",
		},
		{
			name: "unknown flight number",
			args: confirmBookingArgs{FlightNumber: "ZZ99", Passengers: 1},
			want: "rejected:",
		},
		{
			name: "zero passengers",
			args: confirmBookingArgs{FlightNumber: flights[0].FlightNumber, Passengers: 0},
			want: "rejected:",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := newTestSession(t)
			resp, err := runBookingWorkflow(ctx, tt.args, nil)
			if err != nil {
				t.Fatalf("runBookingWorkflow unexpected error: %v", err)
			}
			var out bookingConfirmation
			if err := json.Unmarshal([]byte(resp), &out); err != nil {
				t.Fatalf("unmarshal confirmation response: %v", err)
			}
			if !strings.Contains(out.BookingStatus, tt.want) {
				t.Errorf("booking_status = %q, want to contain %q", out.BookingStatus, tt.want)
			}
			if out.ConfirmationCode != "" {
				t.Errorf("confirmation_code = %q, want empty on rejection", out.ConfirmationCode)
			}
		})
	}
}

func TestRunBookingWorkflowNoFlyReject(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0]

	args := confirmBookingArgs{
		FlightNumber:    sq102.FlightNumber,
		Passengers:      1,
		Names:           []string{"Alice Smith"},
		PassportNumbers: []string{"NF1234567"},
		Date:            "2026-01-05",
	}
	ctx := newTestSession(t)

	resp, err := runBookingWorkflow(ctx, args, nil)
	if err != nil {
		t.Fatalf("runBookingWorkflow no-fly error: %v", err)
	}
	var out bookingConfirmation
	if err := json.Unmarshal([]byte(resp), &out); err != nil {
		t.Fatalf("unmarshal confirmation response: %v", err)
	}
	if !strings.Contains(out.BookingStatus, "rejected") {
		t.Errorf("booking_status = %q, want rejected", out.BookingStatus)
	}
	if out.ConfirmationCode != "" {
		t.Errorf("confirmation_code = %q, want empty on rejection", out.ConfirmationCode)
	}
}

func TestValidateNodeRoutes(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0]
	ctx := newTestSession(t)

	// Valid → no_fly_check.
	st := bookingWorkflowState{Args: confirmBookingArgs{
		FlightNumber: sq102.FlightNumber, Passengers: 1,
	}}
	ev, err := runValidateNode(ctx, st, nil)
	if err != nil {
		t.Fatalf("runValidateNode error: %v", err)
	}
	if len(ev.Routes) != 1 || ev.Routes[0] != nodeNoFlyCheck {
		t.Errorf("routes = %v, want [%s]", ev.Routes, nodeNoFlyCheck)
	}
	got := ev.Output.(bookingWorkflowState)
	if !slicesEqual(got.Args.Names, st.Args.Names) {
		t.Errorf("output state names = %v, want %v", got.Args.Names, st.Args.Names)
	}

	// Empty flight number → reject.
	st2 := bookingWorkflowState{Args: confirmBookingArgs{FlightNumber: "  ", Passengers: 1}}
	ev2, err := runValidateNode(ctx, st2, nil)
	if err != nil {
		t.Fatalf("runValidateNode error: %v", err)
	}
	if len(ev2.Routes) != 1 || ev2.Routes[0] != nodeReject {
		t.Errorf("routes = %v, want [%s]", ev2.Routes, nodeReject)
	}
	got2 := ev2.Output.(bookingWorkflowState)
	if !got2.Rejected {
		t.Errorf("Rejected = false, want true")
	}
	if got2.RejectionReason != "flight number is required" {
		t.Errorf("RejectionReason = %q, want %q", got2.RejectionReason, "flight number is required")
	}
}

func TestNoFlyCheckNodeRoutes(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0]
	ctx := newTestSession(t)

	// NF passport → reject.
	st := bookingWorkflowState{Args: confirmBookingArgs{
		FlightNumber:    sq102.FlightNumber,
		Passengers:      1,
		Names:           []string{"Alice Smith"},
		PassportNumbers: []string{"NF1234567"},
	}}
	ev, err := runNoFlyCheckNode(ctx, st, nil)
	if err != nil {
		t.Fatalf("runNoFlyCheckNode error: %v", err)
	}
	if len(ev.Routes) != 1 || ev.Routes[0] != nodeReject {
		t.Errorf("routes = %v, want [%s]", ev.Routes, nodeReject)
	}
	got := ev.Output.(bookingWorkflowState)
	if got.NoFlyCleared {
		t.Errorf("NoFlyCleared = true, want false")
	}

	// Clean passport → confirm.
	st2 := bookingWorkflowState{Args: confirmBookingArgs{
		FlightNumber:    sq102.FlightNumber,
		Passengers:      1,
		PassportNumbers: []string{"P1234567"},
	}}
	ev2, err := runNoFlyCheckNode(ctx, st2, nil)
	if err != nil {
		t.Fatalf("runNoFlyCheckNode error: %v", err)
	}
	if len(ev2.Routes) != 1 || ev2.Routes[0] != nodeConfirm {
		t.Errorf("routes = %v, want [%s]", ev2.Routes, nodeConfirm)
	}
	got2 := ev2.Output.(bookingWorkflowState)
	if !got2.NoFlyCleared {
		t.Errorf("NoFlyCleared = false, want true")
	}
}

func TestConfirmNodeRoutes(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0]
	ctx := newTestSession(t)

	// Success → end.
	st := bookingWorkflowState{Args: confirmBookingArgs{
		FlightNumber:    sq102.FlightNumber,
		Passengers:      1,
		Names:           []string{"Alice Smith"},
		PassportNumbers: []string{"P1234567"},
		Date:            "2026-01-05",
		Class:           "Business",
	}}
	ev, err := runConfirmNode(ctx, st, nil)
	if err != nil {
		t.Fatalf("runConfirmNode error: %v", err)
	}
	if len(ev.Routes) != 1 || ev.Routes[0] != nodeEnd {
		t.Errorf("routes = %v, want [%s]", ev.Routes, nodeEnd)
	}
	got := ev.Output.(bookingWorkflowState)
	if got.Confirmation.BookingStatus != "flight confirmed" {
		t.Errorf("status = %q, want flight confirmed", got.Confirmation.BookingStatus)
	}
	codeRe := regexp.MustCompile(`^ADK-[A-Z0-9]{6}$`)
	if !codeRe.MatchString(got.Confirmation.ConfirmationCode) {
		t.Errorf("code = %q, want ADK-XXXXXX", got.Confirmation.ConfirmationCode)
	}

	// Booking error → reject.
	st2 := bookingWorkflowState{Args: confirmBookingArgs{
		FlightNumber:    "",
		Passengers:      1,
		Names:           []string{"Alice Smith"},
		PassportNumbers: []string{"P1234567"},
		Date:            "2026-01-05",
	}}
	ev2, err := runConfirmNode(ctx, st2, nil)
	if err != nil {
		t.Fatalf("runConfirmNode error: %v", err)
	}
	if len(ev2.Routes) != 1 || ev2.Routes[0] != nodeReject {
		t.Errorf("routes = %v, want [%s]", ev2.Routes, nodeReject)
	}
	got2 := ev2.Output.(bookingWorkflowState)
	if !got2.Rejected {
		t.Errorf("Rejected = false, want true")
	}
}

func TestRejectNodeLinear(t *testing.T) {
	ctx := newTestSession(t)
	st := bookingWorkflowState{
		Args:            confirmBookingArgs{FlightNumber: "SQ102", Passengers: 1},
		RejectionReason: "no-fly list match",
	}
	out, err := runRejectNode(ctx, st, nil)
	if err != nil {
		t.Fatalf("runRejectNode error: %v", err)
	}
	if !strings.HasPrefix(out.Confirmation.BookingStatus, "rejected:") {
		t.Errorf("confirmation status = %q, want rejected: prefix", out.Confirmation.BookingStatus)
	}
}

func TestEndNodeOutput(t *testing.T) {
	ctx := newTestSession(t)
	st := bookingWorkflowState{
		Confirmation: bookingConfirmation{
			BookingStatus:    "flight confirmed",
			ConfirmationCode: "ADK-AAAAAA",
			FlightNumber:     "SQ102",
			Passengers:       1,
		},
	}
	out, err := runEndNode(ctx, st)
	if err != nil {
		t.Fatalf("runEndNode error: %v", err)
	}
	var conf bookingConfirmation
	if err := json.Unmarshal([]byte(out), &conf); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if conf.ConfirmationCode != "ADK-AAAAAA" {
		t.Errorf("code = %q, want ADK-AAAAAA", conf.ConfirmationCode)
	}
}

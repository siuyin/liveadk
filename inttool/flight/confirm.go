package flight

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/workflow"
)

// nodeTraceFunc is an optional observability callback invoked when a workflow
// node completes. Production passes nil; tests use it to assert node order.
type nodeTraceFunc func(node string, st *bookingWorkflowState)

// runBookingWorkflow runs the booking confirmation workflow and returns the
// terminal confirmation as a JSON string. trace is an optional side-channel
// callback that fires when each node completes; it does not affect output.
func runBookingWorkflow(ctx agent.Context, args confirmBookingArgs,
	trace nodeTraceFunc) (string, error) {

	st := bookingWorkflowState{Args: args}

	validateNode, err := workflow.NewEmittingFunctionNodeWithSchema[bookingWorkflowState, any](
		nodeValidate,
		func(ctx agent.Context, input bookingWorkflowState, emit func(*session.Event) error) (any, error) {
			st := input
			st.Args.FlightNumber = strings.TrimSpace(st.Args.FlightNumber)
			next := nodeNoFlyCheck
			rejectReason := ""
			if st.Args.FlightNumber == "" {
				rejectReason = "flight number is required"
			}
			if rejectReason == "" && st.Args.Passengers <= 0 {
				rejectReason = "invalid passenger count"
			}
			if rejectReason == "" && !flightExists(st.Args.FlightNumber) {
				rejectReason = "flight " + st.Args.FlightNumber + " not found"
			}
			if rejectReason == "" {
				st.StepLog = append(st.StepLog, "validated flight and passenger count")
			}
			if rejectReason != "" {
				next = nodeReject
				st.Rejected = true
				st.RejectionReason = rejectReason
				st.StepLog = append(st.StepLog, "rejected: "+rejectReason)
			}
			if trace != nil {
				trace(nodeValidate, &st)
			}
			log.Printf("booking workflow node=%s next=%s", nodeValidate, next)
			ev := session.NewEvent(ctx, ctx.InvocationID())
			ev.Output = st
			ev.Routes = []string{next}
			if err := emit(ev); err != nil {
				return nil, err
			}
			return nil, nil
		},
		nil, nil, workflow.NodeConfig{},
	)
	if err != nil {
		return "", fmt.Errorf("build validate node: %w", err)
	}

	noFlyCheckNode, err := workflow.NewEmittingFunctionNodeWithSchema[bookingWorkflowState, any](
		nodeNoFlyCheck,
		func(ctx agent.Context, input bookingWorkflowState, emit func(*session.Event) error) (any, error) {
			st := input
			next := nodeConfirm
			rejectReason := ""
			matched := false
			for i, passport := range st.Args.PassportNumbers {
				p := strings.ToUpper(strings.TrimSpace(passport))
				if strings.HasPrefix(p, "NF") {
					st.NoFlyCleared = false
					st.NoFlyReason = fmt.Sprintf("passport %s flagged (%s)", p, st.NoFlyReason)
					rejectReason = fmt.Sprintf("no-fly list match for %s: %s", st.Args.Names[i], st.NoFlyReason)
					next = nodeReject
					matched = true
					break
				}
			}
			if !matched {
				st.NoFlyCleared = true
				st.StepLog = append(st.StepLog, "no-fly list check cleared")
			}
			if rejectReason != "" {
				st.Rejected = true
				st.RejectionReason = rejectReason
				st.StepLog = append(st.StepLog, "rejected: "+rejectReason)
			}
			if trace != nil {
				trace(nodeNoFlyCheck, &st)
			}
			log.Printf("booking workflow node=%s next=%s", nodeNoFlyCheck, next)
			ev := session.NewEvent(ctx, ctx.InvocationID())
			ev.Output = st
			ev.Routes = []string{next}
			if err := emit(ev); err != nil {
				return nil, err
			}
			return nil, nil
		},
		nil, nil, workflow.NodeConfig{},
	)
	if err != nil {
		return "", fmt.Errorf("build no-fly-check node: %w", err)
	}

	confirmNode, err := workflow.NewEmittingFunctionNodeWithSchema[bookingWorkflowState, any](
		nodeConfirm,
		func(ctx agent.Context, input bookingWorkflowState, emit func(*session.Event) error) (any, error) {
			st := input
			resp, err := confirmFlightBooking(st.Args)
			if err != nil {
				return nil, fmt.Errorf("confirm flight booking: %w", err)
			}
			if err := json.Unmarshal([]byte(resp), &st.Confirmation); err != nil {
				return nil, fmt.Errorf("unmarshal confirmation response: %w", err)
			}
			next := nodeEnd
			rejectReason := ""
			if strings.HasPrefix(st.Confirmation.BookingStatus, "error:") {
				rejectReason = st.Confirmation.BookingStatus
				next = nodeReject
			}
			if rejectReason != "" {
				st.Rejected = true
				st.RejectionReason = rejectReason
				st.StepLog = append(st.StepLog, "rejected: "+rejectReason)
			}
			if rejectReason == "" {
				st.StepLog = append(st.StepLog, "booking confirmed: "+st.Confirmation.ConfirmationCode)
			}
			if trace != nil {
				trace(nodeConfirm, &st)
			}
			log.Printf("booking workflow node=%s next=%s", nodeConfirm, next)
			ev := session.NewEvent(ctx, ctx.InvocationID())
			ev.Output = st
			ev.Routes = []string{next}
			if err := emit(ev); err != nil {
				return nil, err
			}
			return nil, nil
		},
		nil, nil, workflow.NodeConfig{},
	)
	if err != nil {
		return "", fmt.Errorf("build confirm node: %w", err)
	}

	rejectNode := workflow.NewFunctionNode[any, any](
		nodeReject,
		func(ctx agent.Context, input any) (any, error) {
			return runRejectNode(ctx, input, trace)
		},
		workflow.NodeConfig{},
	)

	endNode := workflow.NewFunctionNode[any, any](
		nodeEnd,
		func(ctx agent.Context, input any) (any, error) {
			return runEndNode(ctx, input)
		},
		workflow.NodeConfig{},
	)

	edges := []workflow.Edge{
		{From: workflow.Start, To: validateNode},
		{From: validateNode, To: noFlyCheckNode, Route: workflow.StringRoute(nodeNoFlyCheck)},
		{From: validateNode, To: rejectNode, Route: workflow.StringRoute(nodeReject)},
		{From: noFlyCheckNode, To: confirmNode, Route: workflow.StringRoute(nodeConfirm)},
		{From: noFlyCheckNode, To: rejectNode, Route: workflow.StringRoute(nodeReject)},
		{From: confirmNode, To: endNode, Route: workflow.StringRoute(nodeEnd)},
		{From: confirmNode, To: rejectNode, Route: workflow.StringRoute(nodeReject)},
		{From: rejectNode, To: endNode},
	}

	wf, err := workflow.New("booking", edges)
	if err != nil {
		return "", fmt.Errorf("build booking workflow: %w", err)
	}

	var lastOutput any
	for ev, err := range wf.RunNode(ctx, st) {
		if err != nil {
			return "", fmt.Errorf("booking workflow run: %w", err)
		}
		if ev != nil && ev.Output != nil {
			lastOutput = ev.Output
		}
	}

	out, ok := lastOutput.(string)
	if !ok {
		return "", fmt.Errorf("booking workflow produced no confirmation output")
	}
	return out, nil
}

const (
	nodeValidate   = "validate_booking"
	nodeNoFlyCheck = "no_fly_check"
	nodeConfirm    = "confirm_booking"
	nodeReject     = "reject_booking"
	nodeEnd        = "end"
)

type bookingWorkflowState struct {
	Args            confirmBookingArgs
	NoFlyCleared    bool
	NoFlyReason     string
	AssignedSeats   []string
	ProcessedReqs   []string
	Confirmation    bookingConfirmation
	Rejected        bool
	RejectionReason string
	StepLog         []string
}

// asState casts the node input to bookingWorkflowState. The workflow engine
// forwards the predecessor's output as each node's input.
func asState(input any) (bookingWorkflowState, bool) {
	st, ok := input.(bookingWorkflowState)
	return st, ok
}

// Linear node (single successor): returns state directly; FunctionNode wraps
// it as event Output with no Routes, so the unconditional edge fires.
func runRejectNode(ctx agent.InvocationContext, input any, trace nodeTraceFunc) (bookingWorkflowState, error) {
	st, ok := asState(input)
	if !ok {
		return bookingWorkflowState{}, fmt.Errorf("reject node: expected bookingWorkflowState input, got %T", input)
	}
	st.Confirmation = bookingConfirmation{
		BookingStatus:   "rejected: " + st.RejectionReason,
		FlightNumber:    st.Args.FlightNumber,
		Passengers:      st.Args.Passengers,
		Names:           st.Args.Names,
		PassportNumbers: st.Args.PassportNumbers,
		Date:            st.Args.Date,
	}
	if trace != nil {
		trace(nodeReject, &st)
	}
	log.Printf("booking workflow node=%s next=%s", nodeReject, nodeEnd)
	return st, nil
}

// Terminal node (no successors): emits the JSON confirmation as Output,
// captured by the workflow runner as the run result.
func runEndNode(ctx agent.InvocationContext, input any) (string, error) {
	st, ok := asState(input)
	if !ok {
		return "", fmt.Errorf("end node: expected bookingWorkflowState input, got %T", input)
	}
	out, err := json.Marshal(st.Confirmation)
	if err != nil {
		return "", fmt.Errorf("marshal confirmation response: %w", err)
	}
	return string(out), nil
}

func flightExists(flightNumber string) bool {
	for _, f := range allFlights {
		if strings.EqualFold(f.FlightNumber, flightNumber) {
			return true
		}
	}
	return false
}

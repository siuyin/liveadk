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

func runBookingWorkflow(ctx agent.Context, args confirmBookingArgs,
	onNode func(node string, st *bookingWorkflowState)) (string, error) {

	st := bookingWorkflowState{Args: args}

	validateNode := workflow.NewFunctionNode[any, any](
		nodeValidate,
		func(ctx agent.Context, input any) (any, error) {
			return runValidateNode(ctx, input, onNode)
		},
		workflow.NodeConfig{},
	)

	noFlyCheckNode := workflow.NewFunctionNode[any, any](
		nodeNoFlyCheck,
		func(ctx agent.Context, input any) (any, error) {
			return runNoFlyCheckNode(ctx, input, onNode)
		},
		workflow.NodeConfig{},
	)

	confirmNode := workflow.NewFunctionNode[any, any](
		nodeConfirm,
		func(ctx agent.Context, input any) (any, error) {
			return runConfirmNode(ctx, input, onNode)
		},
		workflow.NodeConfig{},
	)

	rejectNode := workflow.NewFunctionNode[any, any](
		nodeReject,
		func(ctx agent.Context, input any) (any, error) {
			return runRejectNode(ctx, input, onNode)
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

// Branching nodes emit *session.Event carrying both the mutated state (as
// Output, forwarded as the successor's input) and a Routes tag for
// conditional graph routing.

func runValidateNode(ctx agent.InvocationContext, input any, onNode func(node string, st *bookingWorkflowState)) (*session.Event, error) {
	st, ok := asState(input)
	if !ok {
		return nil, fmt.Errorf("validate node: expected bookingWorkflowState input, got %T", input)
	}
	st.Args.FlightNumber = strings.TrimSpace(st.Args.FlightNumber)
	if st.Args.FlightNumber == "" {
		return finishNode(ctx, nodeValidate, st, onNode, nodeReject, "flight number is required"), nil
	}
	if st.Args.Passengers <= 0 {
		return finishNode(ctx, nodeValidate, st, onNode, nodeReject, "invalid passenger count"), nil
	}
	if !flightExists(st.Args.FlightNumber) {
		return finishNode(ctx, nodeValidate, st, onNode, nodeReject, "flight "+st.Args.FlightNumber+" not found"), nil
	}
	st.StepLog = append(st.StepLog, "validated flight and passenger count")
	return finishNode(ctx, nodeValidate, st, onNode, nodeNoFlyCheck, ""), nil
}

func runNoFlyCheckNode(ctx agent.InvocationContext, input any, onNode func(node string, st *bookingWorkflowState)) (*session.Event, error) {
	st, ok := asState(input)
	if !ok {
		return nil, fmt.Errorf("no-fly-check node: expected bookingWorkflowState input, got %T", input)
	}
	for i, passport := range st.Args.PassportNumbers {
		p := strings.ToUpper(strings.TrimSpace(passport))
		if strings.HasPrefix(p, "NF") {
			st.NoFlyCleared = false
			st.NoFlyReason = fmt.Sprintf("passport %s flagged (%s)", p, st.NoFlyReason)
			return finishNode(ctx, nodeNoFlyCheck, st, onNode, nodeReject,
				fmt.Sprintf("no-fly list match for %s: %s", st.Args.Names[i], st.NoFlyReason)), nil
		}
	}
	st.NoFlyCleared = true
	st.StepLog = append(st.StepLog, "no-fly list check cleared")
	return finishNode(ctx, nodeNoFlyCheck, st, onNode, nodeConfirm, ""), nil
}

func runConfirmNode(ctx agent.InvocationContext, input any, onNode func(node string, st *bookingWorkflowState)) (*session.Event, error) {
	st, ok := asState(input)
	if !ok {
		return nil, fmt.Errorf("confirm node: expected bookingWorkflowState input, got %T", input)
	}
	resp, err := confirmFlightBooking(st.Args)
	if err != nil {
		return nil, fmt.Errorf("confirm flight booking: %w", err)
	}
	if err := json.Unmarshal([]byte(resp), &st.Confirmation); err != nil {
		return nil, fmt.Errorf("unmarshal confirmation response: %w", err)
	}
	if strings.HasPrefix(st.Confirmation.BookingStatus, "error:") {
		st.Rejected = true
		st.RejectionReason = st.Confirmation.BookingStatus
		st.StepLog = append(st.StepLog, "rejected: "+st.RejectionReason)
		return finishNode(ctx, nodeConfirm, st, onNode, nodeReject, ""), nil
	}
	st.StepLog = append(st.StepLog, "booking confirmed: "+st.Confirmation.ConfirmationCode)
	return finishNode(ctx, nodeConfirm, st, onNode, nodeEnd, ""), nil
}

// Linear node (single successor): returns state directly; FunctionNode wraps
// it as event Output with no Routes, so the unconditional edge fires.
func runRejectNode(ctx agent.InvocationContext, input any, onNode func(node string, st *bookingWorkflowState)) (bookingWorkflowState, error) {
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
	if onNode != nil {
		onNode(nodeReject, &st)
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

func finishNode(ctx agent.InvocationContext, node string, st bookingWorkflowState,
	onNode func(node string, st *bookingWorkflowState), next, rejectReason string) *session.Event {

	if rejectReason != "" {
		st.Rejected = true
		st.RejectionReason = rejectReason
		st.StepLog = append(st.StepLog, "rejected: "+rejectReason)
	}
	if onNode != nil {
		onNode(node, &st)
	}
	log.Printf("booking workflow node=%s next=%s", node, next)
	ev := session.NewEvent(ctx, ctx.InvocationID())
	ev.Output = st
	ev.Routes = []string{next}
	return ev
}

func flightExists(flightNumber string) bool {
	for _, f := range allFlights {
		if strings.EqualFold(f.FlightNumber, flightNumber) {
			return true
		}
	}
	return false
}

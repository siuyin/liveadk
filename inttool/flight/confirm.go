package flight

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

func runBookingWorkflow(ctx context.Context, args confirmBookingArgs,
	onNode func(node string, st *bookingWorkflowState)) (string, error) {
	nodes := map[string]nodeFunc{
		nodeValidate:   validateBookingNode,
		nodeConfirm:    confirmBookingNode,
		nodeNoFlyCheck: noFlyCheckNode,
		nodeReject:     rejectBookingNode,
	}

	st := &bookingWorkflowState{Args: args}
	current := nodeValidate
	for current != nodeEnd {
		fn, ok := nodes[current]
		if !ok {
			return "", fmt.Errorf("unknown workflow node: %q", current)
		}

		next, err := fn(ctx, st)
		if err != nil {
			return "", fmt.Errorf("node %s: %w", current, err)
		}

		log.Printf("booking workflow node=%s next=%s", current, next)
		if onNode != nil {
			onNode(current, st)
		}
		current = next
	}

	out, err := json.Marshal(st.Confirmation)
	if err != nil {
		return "", fmt.Errorf("marshal confirmation response: %w", err)
	}

	return string(out), nil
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

type nodeFunc func(ctx context.Context, st *bookingWorkflowState) (string, error)

func validateBookingNode(_ context.Context, st *bookingWorkflowState) (string, error) {
	st.Args.FlightNumber = strings.TrimSpace(st.Args.FlightNumber)
	if st.Args.FlightNumber == "" {
		return rejectState(st, "flight number is required"), nil
	}
	if st.Args.Passengers <= 0 {
		return rejectState(st, "invalid passenger count"), nil
	}
	if !flightExists(st.Args.FlightNumber) {
		return rejectState(st, "flight "+st.Args.FlightNumber+" not found"), nil
	}
	st.StepLog = append(st.StepLog, "validated flight and passenger count")
	return nodeNoFlyCheck, nil
}

func confirmBookingNode(_ context.Context, st *bookingWorkflowState) (string, error) {
	resp, err := confirmFlightBooking(st.Args)
	if err != nil {
		return "", fmt.Errorf("confirm flight booking: %w", err)
	}
	if err := json.Unmarshal([]byte(resp), &st.Confirmation); err != nil {
		return "", fmt.Errorf("unmarshal confirmation response: %w", err)
	}
	if strings.HasPrefix(st.Confirmation.BookingStatus, "error:") {
		st.Rejected = true
		st.RejectionReason = st.Confirmation.BookingStatus
		st.StepLog = append(st.StepLog, "rejected: "+st.RejectionReason)
		return nodeReject, nil
	}
	st.StepLog = append(st.StepLog, "booking confirmed: "+st.Confirmation.ConfirmationCode)
	return nodeEnd, nil
}

func rejectBookingNode(_ context.Context, st *bookingWorkflowState) (string, error) {
	st.Confirmation = bookingConfirmation{
		BookingStatus:   "rejected: " + st.RejectionReason,
		FlightNumber:    st.Args.FlightNumber,
		Passengers:      st.Args.Passengers,
		Names:           st.Args.Names,
		PassportNumbers: st.Args.PassportNumbers,
		Date:            st.Args.Date,
	}
	return nodeEnd, nil
}

func rejectState(st *bookingWorkflowState, reason string) string {
	st.Rejected = true
	st.RejectionReason = reason
	st.StepLog = append(st.StepLog, "rejected: "+reason)
	return nodeReject
}

func flightExists(flightNumber string) bool {
	for _, f := range allFlights {
		if strings.EqualFold(f.FlightNumber, flightNumber) {
			return true
		}
	}
	return false
}

func noFlyCheckNode(_ context.Context, st *bookingWorkflowState) (string, error) {
	for i, passport := range st.Args.PassportNumbers {
		p := strings.ToUpper(strings.TrimSpace(passport))
		if strings.HasPrefix(p, "NF") {
			st.NoFlyCleared = false
			st.NoFlyReason = fmt.Sprintf("passport %s flagged (%s)", p, st.NoFlyReason)
			return rejectState(st, fmt.Sprintf("no-fly list match for %s: %s", st.Args.Names[i], st.NoFlyReason)), nil
		}

	}
	st.NoFlyCleared = true
	st.StepLog = append(st.StepLog, "no-fly list check cleared")
	return nodeConfirm, nil
}

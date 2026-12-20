package flight

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestRunBookingWorkflowSuccess(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0] // SQ102 exists in testdata

	args := confirmBookingArgs{
		FlightNumber:    sq102.FlightNumber,
		Passengers:      2,
		Names:           []string{"Alice Smith", "Bob Smith"},
		PassportNumbers: []string{"P12345678", "P87654321"},
		Date:            "2026-01-05",
		SpecialRequests: []string{"vegetarian meal", "wheelchair assistance"},
		Class:           "Business",
	}

	var seen []string
	resp, err := runBookingWorkflow(context.Background(), args, func(node string, st *bookingWorkflowState) {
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

	// Workflow should have visited validate, no-fly check then confirm.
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
		name   string
		args   confirmBookingArgs
		want   string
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
			resp, err := runBookingWorkflow(context.Background(), tt.args, nil)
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

func TestConfirmBookingNodeUpdatesState(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0]

	st := &bookingWorkflowState{
		Args: confirmBookingArgs{
			FlightNumber:    sq102.FlightNumber,
			Passengers:      1,
			Names:           []string{"Alice Smith"},
			PassportNumbers: []string{"P12345678"},
			Date:            "2026-01-05",
			SpecialRequests: []string{"vegetarian meal"},
			Class:           "",
		},
	}

	next, err := confirmBookingNode(context.Background(), st)
	if err != nil {
		t.Fatalf("confirmBookingNode error: %v", err)
	}
	if next != nodeEnd {
		t.Errorf("next node = %q, want %q", next, nodeEnd)
	}

	// Confirmation must be populated from confirmFlightBooking's output,
	// including the Class default ("Economy").
	if st.Confirmation.BookingStatus != "flight confirmed" {
		t.Errorf("status = %q, want %q", st.Confirmation.BookingStatus, "flight confirmed")
	}
	codeRe := regexp.MustCompile(`^ADK-[A-Z0-9]{6}$`)
	if !codeRe.MatchString(st.Confirmation.ConfirmationCode) {
		t.Errorf("confirmation_code = %q, want format ADK-XXXXXX", st.Confirmation.ConfirmationCode)
	}
	if st.Confirmation.Class != "Economy" {
		t.Errorf("class = %q, want %q (default)", st.Confirmation.Class, "Economy")
	}
	if st.Confirmation.FlightNumber != sq102.FlightNumber {
		t.Errorf("flight_number = %q, want %q", st.Confirmation.FlightNumber, sq102.FlightNumber)
	}
	if !slicesEqual(st.Confirmation.SpecialRequests, st.Args.SpecialRequests) {
		t.Errorf("special_requests = %q, want %q", st.Confirmation.SpecialRequests, st.Args.SpecialRequests)
	}

	// StepLog must record the confirmation.
	found := false
	for _, s := range st.StepLog {
		if strings.HasPrefix(s, "booking confirmed: "+st.Confirmation.ConfirmationCode) {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("StepLog does not contain booking confirmation entry: %v", st.StepLog)
	}
}

func TestNoFlyCheckNodeRejects(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0]

	// NF-prefix passport should trigger a no-fly rejection.
	st := &bookingWorkflowState{
		Args: confirmBookingArgs{
			FlightNumber:    sq102.FlightNumber,
			Passengers:      1,
			Names:           []string{"Alice Smith"},
			PassportNumbers: []string{"NF1234567"},
			Date:            "2026-01-05",
		},
	}
	next, err := noFlyCheckNode(context.Background(), st)
	if err != nil {
		t.Fatalf("noFlyCheckNode error: %v", err)
	}
	if next != nodeReject {
		t.Errorf("next node = %q, want %q", next, nodeReject)
	}
	if st.NoFlyCleared {
		t.Errorf("NoFlyCleared = true, want false")
	}

	// Normal passport should clear.
	st2 := &bookingWorkflowState{
		Args: confirmBookingArgs{
			FlightNumber:    sq102.FlightNumber,
			Passengers:      1,
			Names:           []string{"Alice Smith"},
			PassportNumbers: []string{"P1234567"},
			Date:            "2026-01-05",
		},
	}
	next, err = noFlyCheckNode(context.Background(), st2)
	if err != nil {
		t.Fatalf("noFlyCheckNode error: %v", err)
	}
	if next != nodeConfirm {
		t.Errorf("next node = %q, want %q", next, nodeConfirm)
	}
	if !st2.NoFlyCleared {
		t.Errorf("NoFlyCleared = false, want true")
	}
}

func TestConfirmBookingNodeRejects(t *testing.T) {
	st := &bookingWorkflowState{
		Args: confirmBookingArgs{
			FlightNumber:    "",
			Passengers:      1,
			Names:           []string{"Alice Smith"},
			PassportNumbers: []string{"P1234567"},
			Date:            "2026-01-05",
		},
	}
	next, err := confirmBookingNode(context.Background(), st)
	if err != nil {
		t.Fatalf("confirmBookingNode error: %v", err)
	}
	if next != nodeReject {
		t.Errorf("next node = %q, want %q", next, nodeReject)
	}
	if !st.Rejected {
		t.Errorf("Rejected = false, want true")
	}
	if !strings.HasPrefix(st.RejectionReason, "error:") {
		t.Errorf("RejectionReason = %q, want error: prefix", st.RejectionReason)
	}
}

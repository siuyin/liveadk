package flight

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// loadTestFlights reads the shared dummy flight data used by both the tool
// and its tests, keeping them from drifting apart.
func loadTestFlights(t *testing.T) []flight {
	t.Helper()
	data, err := os.ReadFile("testdata/flights.json")
	if err != nil {
		t.Fatalf("read testdata/flights.json: %v", err)
	}
	var flights []flight
	if err := json.Unmarshal(data, &flights); err != nil {
		t.Fatalf("unmarshal testdata/flights.json: %v", err)
	}
	return flights
}

func TestWeekdayFromDate(t *testing.T) {
	tests := []struct {
		date    string
		want    string
		wantErr bool
	}{
		{"2026-01-05", "Monday", false},
		{"2026-01-06", "Tuesday", false},
		{"05 Jan 2006", "Thursday", false},
		{"Jan 05, 2006", "Thursday", false},
		{"2026-01-05T00:00:00Z", "Monday", false},
		{"", "", true},
		{"not-a-date", "", true},
	}
	for _, tt := range tests {
		got, err := weekdayFromDate(tt.date)
		if tt.wantErr {
			if err == nil {
				t.Errorf("weekdayFromDate(%q) expected error, got %q", tt.date, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("weekdayFromDate(%q) unexpected error: %v", tt.date, err)
			continue
		}
		if got != tt.want {
			t.Errorf("weekdayFromDate(%q) = %q, want %q", tt.date, got, tt.want)
		}
	}
}

func TestWeekdayFromDateRelative(t *testing.T) {
	origNow := nowFunc
	defer func() { nowFunc = origNow }()
	// Fixed reference: Sunday 2026-01-04.
	nowFunc = func() time.Time {
		return time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	}

	tests := []struct {
		date    string
		want    string
		wantErr bool
	}{
		{"today", "Sunday", false},
		{"Tomorrow", "Monday", false},
		{"tomorrow", "Monday", false},
		{"in 3 days", "Wednesday", false},
		{"in two days time", "Tuesday", false},
		{"IN 5 DAYS", "Friday", false},
		{"in 2 weeks", "Sunday", false},          // 2026-01-18 is a Sunday
		{"next week, monday", "Monday", false},   // 2026-01-12
		{"Next Week, Friday", "Friday", false},   // 2026-01-16
		{"next week, tuesday", "Tuesday", false}, // 2026-01-13
		{"yesterday", "Saturday", false},         // 2026-01-03
		{"", "", true},
		{"not-a-date", "", true},
		{"next week", "", true},
		{"last friday", "", true},
	}
	for _, tt := range tests {
		got, err := weekdayFromDate(tt.date)
		if tt.wantErr {
			if err == nil {
				t.Errorf("weekdayFromDate(%q) expected error, got %q", tt.date, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("weekdayFromDate(%q) unexpected error: %v", tt.date, err)
			continue
		}
		if got != tt.want {
			t.Errorf("weekdayFromDate(%q) = %q, want %q", tt.date, got, tt.want)
		}
	}
}

func TestCodeFor(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"singapore", "SIN"},
		{"Singapore", "SIN"},
		{"SIN", "SIN"},
		{"sin", "SIN"},
		{"london", "LHR"},
		{"London", "LHR"},
		{"new york", "JFK"},
		{"New York", "JFK"},
		{"JFK", "JFK"},
		{"LAX", "LAX"},
	}
	for _, tt := range tests {
		if got := codeFor(tt.in); got != tt.want {
			t.Errorf("codeFor(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSearchFlights(t *testing.T) {
	flights := loadTestFlights(t)

	tests := []struct {
		name    string
		args    flightBookingArgs
		wantMsg string
		wantMin int
		wantErr bool
	}{
		{
			name:    "SIN to LHR on Monday (multiple options)",
			args:    flightBookingArgs{Origin: "SIN", Destination: "LHR", Passengers: 1, Date: "2026-01-05"},
			wantMsg: "Found",
			wantMin: 3,
		},
		{
			name:    "SIN to LHR on Tuesday (multiple options)",
			args:    flightBookingArgs{Origin: "SIN", Destination: "LHR", Passengers: 1, Date: "2026-01-06"},
			wantMsg: "Found",
			wantMin: 2,
		},
		{
			name:    "LHR to SIN on Monday (multiple options)",
			args:    flightBookingArgs{Origin: "LHR", Destination: "SIN", Passengers: 1, Date: "2026-01-05"},
			wantMsg: "Found",
			wantMin: 3,
		},
		{
			name:    "LHR to SIN no date",
			args:    flightBookingArgs{Origin: "LHR", Destination: "SIN", Passengers: 1},
			wantMsg: "Found",
		},
		{
			name:    "city names resolved",
			args:    flightBookingArgs{Origin: "singapore", Destination: "new york", Passengers: 1, Date: "2026-01-07"},
			wantMsg: "Found",
		},
		{
			name:    "SIN to JFK on Monday (multiple options)",
			args:    flightBookingArgs{Origin: "SIN", Destination: "JFK", Passengers: 1, Date: "2026-01-05"},
			wantMsg: "Found",
			wantMin: 2,
		},
		{
			name:    "JFK to SIN on Monday (multiple options)",
			args:    flightBookingArgs{Origin: "JFK", Destination: "SIN", Passengers: 1, Date: "2026-01-05"},
			wantMsg: "Found",
			wantMin: 2,
		},
		{
			name:    "invalid date errors",
			args:    flightBookingArgs{Origin: "SIN", Destination: "LHR", Passengers: 1, Date: "garbage"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expected := expectedMatches(flights, tt.args)

			resp, err := searchFlights(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Errorf("searchFlights(%+v) expected error, got nil", tt.args)
				}
				return
			}
			if err != nil {
				t.Errorf("searchFlights(%+v) unexpected error: %v", tt.args, err)
				return
			}
			if !strings.HasPrefix(resp.Message, tt.wantMsg) {
				t.Errorf("searchFlights message = %q, want prefix %q", resp.Message, tt.wantMsg)
			}
			// Count bounds: when <=3 matches, all are returned; when >3, a random
			// subset of 0..3 is returned.
			if len(expected) <= 3 {
				if resp.Count != len(expected) {
					t.Errorf("searchFlights count = %d, want %d", resp.Count, len(expected))
				}
				if resp.Count < tt.wantMin {
					t.Errorf("searchFlights count = %d, want at least %d", resp.Count, tt.wantMin)
				}
			} else {
				if resp.Count < 0 || resp.Count > 3 {
					t.Errorf("searchFlights count = %d, want 0..3", resp.Count)
				}
			}
			if len(resp.Flights) != resp.Count {
				t.Errorf("searchFlights len(flights) = %d, count = %d", len(resp.Flights), resp.Count)
			}
			// Every returned flight must be among the expected matches.
			expectedSet := make(map[string]bool)
			for _, f := range expected {
				expectedSet[f.FlightNumber] = true
			}
			for _, f := range resp.Flights {
				if !expectedSet[f.FlightNumber] {
					t.Errorf("searchFlights returned unexpected flight %s", f.FlightNumber)
				}
				if f.OriginCode != codeFor(tt.args.Origin) || f.DestinationCode != codeFor(tt.args.Destination) {
					t.Errorf("returned flight %s wrong route: %s->%s", f.FlightNumber, f.OriginCode, f.DestinationCode)
				}
			}
		})
	}
}

// slicesEqual reports whether two string slices contain the same elements
// in the same order.
func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// expectedMatches replicates searchFlights' route + day filter independently,
// so tests stay in sync with testdata without hardcoding flight numbers.
func expectedMatches(flights []flight, args flightBookingArgs) []flight {
	origin := codeFor(args.Origin)
	dest := codeFor(args.Destination)
	var matches []flight
	for _, f := range flights {
		if f.OriginCode != origin || f.DestinationCode != dest {
			continue
		}
		if args.Date != "" {
			weekday, err := weekdayFromDate(args.Date)
			if err != nil {
				return nil
			}
			found := false
			for _, day := range f.DaysOfWeek {
				if strings.EqualFold(day, "daily") || strings.EqualFold(day, weekday) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		matches = append(matches, f)
	}
	return matches
}

func TestSearchFlightsRelativeDate(t *testing.T) {
	origNow := nowFunc
	defer func() { nowFunc = origNow }()
	// Fixed reference: Sunday 2026-01-04.
	nowFunc = func() time.Time {
		return time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	}

	// SIN->LHR flies Monday, Wednesday, Friday, Sunday. "tomorrow" is Monday
	// 2026-01-05.
	resp, err := searchFlights(flightBookingArgs{
		Origin:      "SIN",
		Destination: "LHR",
		Passengers:  1,
		Date:        "tomorrow",
	})
	if err != nil {
		t.Fatalf("searchFlights relative date error: %v", err)
	}
	if resp.Count < 1 {
		t.Errorf("expected >=1 flight for tomorrow (Monday), got %d", resp.Count)
	}
	for _, f := range resp.Flights {
		if f.OriginCode != "SIN" || f.DestinationCode != "LHR" {
			t.Errorf("wrong route %s->%s", f.OriginCode, f.DestinationCode)
		}
		found := false
		for _, day := range f.DaysOfWeek {
			if strings.EqualFold(day, "Monday") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("flight %s not available Monday", f.FlightNumber)
		}
	}

	// "in 2 weeks" is Sunday 2026-01-18, also a flying day for SIN->LHR.
	resp2, err := searchFlights(flightBookingArgs{
		Origin:      "SIN",
		Destination: "LHR",
		Passengers:  1,
		Date:        "in 2 weeks",
	})
	if err != nil {
		t.Fatalf("searchFlights relative date error: %v", err)
	}
	if resp2.Count < 1 {
		t.Errorf("expected >=1 flight for 'in 2 weeks' (Sunday), got %d", resp2.Count)
	}
}

func TestNewFlightBooking(t *testing.T) {
	tool, err := NewFlightBooking()
	if err != nil {
		t.Fatalf("NewFlightBooking() error: %v", err)
	}
	if tool == nil {
		t.Fatal("NewFlightBooking() returned nil tool")
	}
	if got := tool.Name(); got != "flightBookingTool" {
		t.Errorf("tool.Name() = %q, want %q", got, "flightBookingTool")
	}
	if got := tool.Description(); got == "" {
		t.Errorf("tool.Description() is empty")
	}
	if tool.IsLongRunning() {
		t.Errorf("tool.IsLongRunning() = true, want false")
	}
}

func TestFlightDetailsSortsByEconomy(t *testing.T) {
	flights := loadTestFlights(t)
	// Pick 3 flights with different economy prices, in scrambled order.
	// flights[0]=SQ102(899), flights[1]=SQ103(949), flights[5]=SQ101(899)
	src := []flight{flights[0], flights[1], flights[5]}
	resp := flightBookingResponse{
		Count:   3,
		Message: "Found 3 flights.",
		Flights: src,
	}

	got := flightDetails(resp, 1)
	var out flightBookingResponse
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("unmarshal flightDetails output: %v", err)
	}
	for i := 1; i < len(out.Flights); i++ {
		if out.Flights[i].PriceEconomy < out.Flights[i-1].PriceEconomy {
			t.Errorf("flightDetails not sorted by economy: index %d = %d, index %d = %d",
				i-1, out.Flights[i-1].PriceEconomy, i, out.Flights[i].PriceEconomy)
		}
	}
	// Verify all three flights are present (order-independent set check).
	wantNumbers := map[string]bool{"SQ102": true, "SQ103": true, "SQ101": true}
	for _, f := range out.Flights {
		if !wantNumbers[f.FlightNumber] {
			t.Errorf("flightDetails returned unexpected flight %s", f.FlightNumber)
		}
	}
}

func TestSearchFlightsRandomSubsetBounds(t *testing.T) {
	flights := loadTestFlights(t)
	// Compute expected LHR->JFK (no date) matches from testdata.
	expected := expectedMatches(flights, flightBookingArgs{Origin: "LHR", Destination: "JFK", Passengers: 1})

	for i := 0; i < 20; i++ {
		resp, err := searchFlights(flightBookingArgs{
			Origin:      "LHR",
			Destination: "JFK",
			Passengers:  1,
		})
		if err != nil {
			t.Fatalf("searchFlights iteration %d: %v", i, err)
		}
		// When >3 matches, a random subset of 0..3 is returned.
		if len(expected) <= 3 {
			if resp.Count != len(expected) {
				t.Errorf("iteration %d: count = %d, want %d", i, resp.Count, len(expected))
			}
		} else {
			if resp.Count < 0 || resp.Count > 3 {
				t.Errorf("iteration %d: count = %d, want 0..3", i, resp.Count)
			}
		}
		if len(resp.Flights) != resp.Count {
			t.Errorf("iteration %d: len(flights) = %d, count = %d", i, len(resp.Flights), resp.Count)
		}
		for _, f := range resp.Flights {
			if f.OriginCode != "LHR" || f.DestinationCode != "JFK" {
				t.Errorf("iteration %d: wrong route %s->%s", i, f.OriginCode, f.DestinationCode)
			}
		}
	}
}

func TestFlightDetails(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0] // SQ102: economy 899, business 3499
	resp := flightBookingResponse{
		Count:   1,
		Message: "Found 1 flight.",
		Flights: []flight{sq102},
	}

	got := flightDetails(resp, 2)
	if got == "" {
		t.Fatal("flightDetails returned empty string")
	}

	var out flightBookingResponse
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("unmarshal flightDetails output: %v", err)
	}
	if out.Count != 1 {
		t.Errorf("flightDetails count = %d, want 1", out.Count)
	}
	if len(out.Flights) != 1 {
		t.Fatalf("flightDetails flights = %d, want 1", len(out.Flights))
	}
	if out.Flights[0].PriceEconomy != sq102.PriceEconomy*2 {
		t.Errorf("flightDetails economy total = %d, want %d", out.Flights[0].PriceEconomy, sq102.PriceEconomy*2)
	}
	if out.Flights[0].PriceBusiness != sq102.PriceBusiness*2 {
		t.Errorf("flightDetails business total = %d, want %d", out.Flights[0].PriceBusiness, sq102.PriceBusiness*2)
	}
}

func TestGenerateConfirmationCode(t *testing.T) {
	code1 := generateConfirmationCode()
	code2 := generateConfirmationCode()

	if code1 == "" {
		t.Fatal("generateConfirmationCode returned empty string")
	}

	codeRe := regexp.MustCompile(`^ADK-[A-Z0-9]{6}$`)
	if !codeRe.MatchString(code1) {
		t.Errorf("generateConfirmationCode = %q, want format ADK-XXXXXX", code1)
	}
	if !codeRe.MatchString(code2) {
		t.Errorf("generateConfirmationCode = %q, want format ADK-XXXXXX", code2)
	}
	if code1 == code2 {
		t.Errorf("generateConfirmationCode returned the same code twice: %q", code1)
	}
}

func TestConfirmFlightBookingSuccess(t *testing.T) {
	flights := loadTestFlights(t)
	sq102 := flights[0] // SQ102 exists in testdata

	names := []string{"Alice Smith", "Bob Smith"}
	passports := []string{"P12345678", "P87654321"}
	specialRequests := []string{"vegetarian meal", "wheelchair assistance"}
	resp, err := confirmFlightBooking(confirmBookingArgs{
		FlightNumber:    sq102.FlightNumber,
		Passengers:      2,
		Names:           names,
		PassportNumbers: passports,
		Date:            "2026-01-05",
		SpecialRequests: specialRequests,
		Class:           "Business",
	})
	if err != nil {
		t.Fatalf("confirmFlightBooking success error: %v", err)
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
	if !slicesEqual(out.Names, names) {
		t.Errorf("names = %q, want %q", out.Names, names)
	}
	if !slicesEqual(out.PassportNumbers, passports) {
		t.Errorf("passport_numbers = %q, want %q", out.PassportNumbers, passports)
	}
	if out.Date != "2026-01-05" {
		t.Errorf("date = %q, want %q", out.Date, "2026-01-05")
	}
	if !slicesEqual(out.SpecialRequests, specialRequests) {
		t.Errorf("special_requests = %q, want %q", out.SpecialRequests, specialRequests)
	}
	if out.Class != "Business" {
		t.Errorf("class = %q, want %q", out.Class, "Business")
	}
}

func TestConfirmFlightBookingErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    confirmBookingArgs
		wantErr bool
		wantMsg string
	}{
		{
			name:    "empty flight number",
			args:    confirmBookingArgs{FlightNumber: "", Passengers: 1},
			wantErr: true,
			wantMsg: "error",
		},
		{
			name:    "unknown flight number",
			args:    confirmBookingArgs{FlightNumber: "ZZ99", Passengers: 1},
			wantErr: true,
			wantMsg: "error",
		},
		{
			name:    "zero passengers",
			args:    confirmBookingArgs{FlightNumber: "SQ102", Passengers: 0},
			wantErr: true,
			wantMsg: "error",
		},
		{
			name:    "negative passengers",
			args:    confirmBookingArgs{FlightNumber: "SQ102", Passengers: -1},
			wantErr: true,
			wantMsg: "error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := confirmFlightBooking(tt.args)
			if err != nil {
				t.Fatalf("confirmFlightBooking unexpected error: %v", err)
			}

			var out bookingConfirmation
			if err := json.Unmarshal([]byte(resp), &out); err != nil {
				t.Fatalf("unmarshal confirmation response: %v", err)
			}
			if !strings.Contains(strings.ToLower(out.BookingStatus), tt.wantMsg) {
				t.Errorf("booking_status = %q, want to contain %q", out.BookingStatus, tt.wantMsg)
			}
			if out.ConfirmationCode != "" {
				t.Errorf("confirmation_code = %q, want empty on error", out.ConfirmationCode)
			}
			if len(out.Names) != 0 {
				t.Errorf("names = %q, want empty on error", out.Names)
			}
			if len(out.PassportNumbers) != 0 {
				t.Errorf("passport_numbers = %q, want empty on error", out.PassportNumbers)
			}
			if out.Date != "" {
				t.Errorf("date = %q, want empty on error", out.Date)
			}
			if len(out.SpecialRequests) != 0 {
				t.Errorf("special_requests = %q, want empty on error", out.SpecialRequests)
			}
			if out.Class != "" {
				t.Errorf("class = %q, want empty on error", out.Class)
			}
		})
	}
}

func TestNewConfirmFlightBooking(t *testing.T) {
	tool, err := NewConfirmFlightBooking()
	if err != nil {
		t.Fatalf("NewConfirmFlightBooking() error: %v", err)
	}
	if tool == nil {
		t.Fatal("NewConfirmFlightBooking() returned nil tool")
	}
	if got := tool.Name(); got != "confirmFlightBookingTool" {
		t.Errorf("tool.Name() = %q, want %q", got, "confirmFlightBookingTool")
	}
	if got := tool.Description(); got == "" {
		t.Errorf("tool.Description() is empty")
	}
	if tool.IsLongRunning() {
		t.Errorf("tool.IsLongRunning() = true, want false")
	}
}

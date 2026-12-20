// Package flight provides ADK tools for flight search and confirmation.
package flight

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

//go:embed testdata/flights.json
var flightEmbed embed.FS

// allFlights is dummy data covering all directions between Singapore,
// London and New York. Loaded from testdata/flights.json at init time.
var allFlights []flight

func init() {
	data, err := flightEmbed.ReadFile("testdata/flights.json")
	if err != nil {
		log.Fatalf("load testdata/flights.json: %v", err)
	}
	if err := json.Unmarshal(data, &allFlights); err != nil {
		log.Fatalf("parse testdata/flights.json: %v", err)
	}
}

// nowFunc is the injectable clock; tests override it with a fixed time.
var nowFunc = time.Now

// rng is seeded with a fixed value so flight selection is reproducible.
var rng = rand.New(rand.NewSource(42))

// flightBookingArgs are the inputs to the flight booking tool.
type flightBookingArgs struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Passengers  int    `json:"passengers"`
	Date        string `json:"date"`
}

// flight is a dummy flight between two airports.
type flight struct {
	FlightNumber    string   `json:"flight_number"`
	OriginCode      string   `json:"origin_code"`
	DestinationCode string   `json:"destination_code"`
	Origin          string   `json:"origin"`
	Destination     string   `json:"destination"`
	DepartureTime   string   `json:"departure_time"`
	ArrivalTime     string   `json:"arrival_time"`
	DaysOfWeek      []string `json:"days_of_week"`
	PriceEconomy    int      `json:"price_economy_usd"`
	PriceBusiness   int      `json:"price_business_usd"`
}

type flightBookingResponse struct {
	Count   int      `json:"count"`
	Message string   `json:"message"`
	Flights []flight `json:"flights"`
}

// cityToCode maps city names to their airport codes.
var cityToCode = map[string]string{
	"singapore": "SIN",
	"london":    "LHR",
	"new york":  "JFK",
}

// wordToNum maps written number words to their integer value.
var wordToNum = map[string]int{
	"zero":  0,
	"one":   1,
	"a":     1,
	"an":    1,
	"two":   2,
	"three": 3,
	"four":  4,
	"five":  5,
	"six":   6,
	"seven": 7,
	"eight": 8,
	"nine":  9,
	"ten":  10,
}

// weekdays maps weekday names (any case) to their time.Weekday value.
var weekdays = map[string]time.Weekday{
	"monday":    time.Monday,
	"tuesday":   time.Tuesday,
	"wednesday": time.Wednesday,
	"thursday":  time.Thursday,
	"friday":    time.Friday,
	"saturday":  time.Saturday,
	"sunday":    time.Sunday,
}

var (
	inDaysRe   = regexp.MustCompile(`(?i)^\s*in\s+(\w+)\s+days(?:\s+time)?\s*$`)
	inWeeksRe  = regexp.MustCompile(`(?i)^\s*in\s+(\w+)\s+weeks(?:\s+time)?\s*$`)
	nextWeekRe = regexp.MustCompile(`(?i)^\s*next\s+week\s*,\s*(\w+)\s*$`)
)

// relativeDateOffset returns the day offset from nowFunc() for relative date
// expressions such as "today", "tomorrow", "in 3 days", "in two days time",
// "in 2 weeks", and "next week, monday".
func relativeDateOffset(date string) (int, error) {
	date = strings.TrimSpace(date)
	lower := strings.ToLower(date)

	if lower == "today" {
		return 0, nil
	}
	if lower == "tomorrow" {
		return 1, nil
	}
	if lower == "yesterday" {
		return -1, nil
	}

	if m := inDaysRe.FindStringSubmatch(lower); m != nil {
		n, ok := wordToNum[m[1]]
		if !ok {
			parsed, err := strconv.Atoi(m[1])
			if err != nil {
				return 0, fmt.Errorf("unknown number %q", m[1])
			}
			n = parsed
			ok = true
		}
		return n, nil
	}

	if m := inWeeksRe.FindStringSubmatch(lower); m != nil {
		n, ok := wordToNum[m[1]]
		if !ok {
			parsed, err := strconv.Atoi(m[1])
			if err != nil {
				return 0, fmt.Errorf("unknown number %q", m[1])
			}
			n = parsed
			ok = true
		}
		return n * 7, nil
	}

	if m := nextWeekRe.FindStringSubmatch(lower); m != nil {
		wd, ok := weekdays[m[1]]
		if !ok {
			return 0, fmt.Errorf("unknown weekday %q", m[1])
		}
		now := nowFunc()
		// Days from now to the same weekday next week = 7 + (wd - now.Weekday() mod 7).
		days := 7 + int(wd-now.Weekday())
		for days < 0 {
			days += 7
		}
		return days, nil
	}

	return 0, fmt.Errorf("unable to parse relative date %q", date)
}

// weekdayFromDate parses a date string in several layouts and returns the
// weekday name (e.g. "Monday"). Absolute dates take priority; relative
// expressions ("tomorrow", "in 3 days", "next week, monday") are resolved
// against nowFunc().
func weekdayFromDate(date string) (string, error) {
	layouts := []string{
		"2006-01-02",
		"02 Jan 2006",
		"Jan 02, 2006",
		time.RFC3339,
	}
	var t time.Time
	var err error
	for _, layout := range layouts {
		t, err = time.Parse(layout, date)
		if err == nil {
			return t.Weekday().String(), nil
		}
	}

	offset, err := relativeDateOffset(date)
	if err != nil {
		return "", fmt.Errorf("unable to parse date %q", date)
	}
	return nowFunc().AddDate(0, 0, offset).Weekday().String(), nil
}

// codeFor resolves an origin/destination string to an airport code.
// City names are case-insensitively mapped; bare codes are uppercased.
func codeFor(s string) string {
	s = strings.TrimSpace(s)
	if code, ok := cityToCode[strings.ToLower(s)]; ok {
		return code
	}
	return strings.ToUpper(s)
}

// searchFlights filters the dummy data by origin, destination and optional
// date. It returns the matches and a human-readable message.
func searchFlights(args flightBookingArgs) (flightBookingResponse, error) {
	origin := codeFor(args.Origin)
	dest := codeFor(args.Destination)

	var matches []flight
	for _, f := range allFlights {
		if f.OriginCode != origin || f.DestinationCode != dest {
			continue
		}
		if args.Date != "" {
			weekday, err := weekdayFromDate(args.Date)
			if err != nil {
				return flightBookingResponse{}, err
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

	// Return a random subset of 0 to 3 matching flights.
	if len(matches) > 3 {
		subset := make([]flight, len(matches))
		copy(subset, matches)
		rng.Shuffle(len(subset), func(i, j int) {
			subset[i], subset[j] = subset[j], subset[i]
		})
		n := rng.Intn(4) // 0..3
		matches = subset[:n]
	}

	var sb strings.Builder
	if len(matches) == 0 {
		originName := cityName(origin)
		destName := cityName(dest)
		if args.Date != "" {
			fmt.Fprintf(&sb, "No flights found from %s to %s on %s.", originName, destName, args.Date)
		} else {
			fmt.Fprintf(&sb, "No flights found from %s to %s.", originName, destName)
		}
		return flightBookingResponse{Count: 0, Message: sb.String()}, nil
	}

	originName := cityName(origin)
	destName := cityName(dest)
	if args.Date != "" {
		weekday, _ := weekdayFromDate(args.Date)
		fmt.Fprintf(&sb, "Found %d flights from %s to %s on %s.", len(matches), originName, destName, weekday)
	} else {
		fmt.Fprintf(&sb, "Found %d flights from %s to %s.", len(matches), originName, destName)
	}
	return flightBookingResponse{
		Count:   len(matches),
		Message: sb.String(),
		Flights: matches,
	}, nil
}

// cityName returns the friendly city name for an airport code.
func cityName(code string) string {
	switch code {
	case "SIN":
		return "Singapore"
	case "LHR":
		return "London"
	case "JFK":
		return "New York"
	default:
		return code
	}
}

// flightDetails sorts flights by lowest economy price first, scales
// per-seat prices by the number of passengers, and returns the JSON string.
func flightDetails(resp flightBookingResponse, passengers int) string {
	slices.SortFunc(resp.Flights, func(a, b flight) int {
		if a.PriceEconomy < b.PriceEconomy {
			return -1
		}
		if a.PriceEconomy > b.PriceEconomy {
			return 1
		}
		return 0
	})
	for i := range resp.Flights {
		f := &resp.Flights[i]
		f.PriceEconomy = f.PriceEconomy * passengers
		f.PriceBusiness = f.PriceBusiness * passengers
	}
	out, err := json.Marshal(resp)
	if err != nil {
		return ""
	}
	return string(out)
}

// NewFlightBooking creates a flight booking tool backed by dummy data.
func NewFlightBooking() (tool.Tool, error) {
	return functiontool.New(functiontool.Config{
		Name:        "flightBookingTool",
		Description: "Search for available flights between Singapore, London and New York. Provide origin, destination, number of passengers and desired departure date.",
	}, func(ctx agent.Context, args flightBookingArgs) (string, error) {
		log.Printf("flight booking search: %+v", args)
		resp, err := searchFlights(args)
		if err != nil {
			return "", fmt.Errorf("flight search: %w", err)
		}
		return flightDetails(resp, args.Passengers), nil
	})
}

// confirmBookingArgs are the inputs to the confirm flight booking tool.
type confirmBookingArgs struct {
	FlightNumber    string   `json:"flight_number"`
	Passengers      int      `json:"passengers"`
	Names           []string `json:"names"`
	PassportNumbers []string `json:"passport_numbers"`
	Date            string   `json:"date"`
	SpecialRequests []string `json:"special_requests"`
	Class           string   `json:"class"`
}

// bookingConfirmation is the response from the confirm flight booking tool.
type bookingConfirmation struct {
	BookingStatus    string   `json:"booking_status"`
	ConfirmationCode string   `json:"confirmation_code"`
	FlightNumber     string   `json:"flight_number"`
	Passengers       int      `json:"passengers"`
	Names            []string `json:"names"`
	PassportNumbers  []string `json:"passport_numbers"`
	Date             string   `json:"date"`
	SpecialRequests  []string `json:"special_requests"`
	Class            string   `json:"class"`
}

// generateConfirmationCode returns a random confirmation code like ADK-XXXXXX.
func generateConfirmationCode() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := make([]byte, 6)
	for i := range code {
		code[i] = charset[rng.Intn(len(charset))]
	}
	return "ADK-" + string(code)
}

// confirmFlightBooking confirms a flight booking and returns a JSON string.
func confirmFlightBooking(args confirmBookingArgs) (string, error) {
	args.FlightNumber = strings.TrimSpace(args.FlightNumber)
	if args.FlightNumber == "" {
		return bookingConfirmationError("flight number is required"), nil
	}
	if args.Passengers <= 0 {
		return bookingConfirmationError("invalid passenger count"), nil
	}

	if args.Class == "" {
		args.Class = "Economy"
	}

	found := false
	for _, f := range allFlights {
		if strings.EqualFold(f.FlightNumber, args.FlightNumber) {
			found = true
			break
		}
	}
	if !found {
		return bookingConfirmationError("flight " + args.FlightNumber + " not found"), nil
	}

	resp := bookingConfirmation{
		BookingStatus:    "flight confirmed",
		ConfirmationCode: generateConfirmationCode(),
		FlightNumber:     args.FlightNumber,
		Passengers:       args.Passengers,
		Names:            args.Names,
		PassportNumbers:  args.PassportNumbers,
		Date:             args.Date,
		SpecialRequests:  args.SpecialRequests,
		Class:            args.Class,
	}
	out, err := json.Marshal(resp)
	if err != nil {
		return "", fmt.Errorf("marshal confirmation response: %w", err)
	}
	return string(out), nil
}

// bookingConfirmationError returns a JSON error confirmation string.
func bookingConfirmationError(message string) string {
	resp := bookingConfirmation{
		BookingStatus:    "error: " + message,
		ConfirmationCode: "",
	}
	out, err := json.Marshal(resp)
	if err != nil {
		return ""
	}
	return string(out)
}

// NewConfirmFlightBooking creates a flight booking confirmation tool backed by dummy data.
func NewConfirmFlightBooking() (tool.Tool, error) {
	return functiontool.New(functiontool.Config{
		Name: "confirmFlightBookingTool",
		Description: `Confirm or book a specific flight.
Provide flight number, number of passengers, passenger names, passport numbers, departure date, class (economy or business), and any optional special requests (e.g. vegetarian meal, wheelchair assistance).`,
	}, func(ctx agent.Context, args confirmBookingArgs) (string, error) {
		log.Printf("flight booking confirm: %+v", args)
		return runBookingWorkflow(ctx, args, nil)
	})
}

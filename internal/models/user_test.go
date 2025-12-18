package models

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Person born exactly 30 years ago today",
			dob:      time.Now().AddDate(-30, 0, 0),
			expected: 30,
		},
		{
			name:     "Person born 25 years ago, birthday is tomorrow",
			dob:      time.Now().AddDate(-25, 0, 1),
			expected: 24,
		},
		{
			name:     "Person born 25 years ago, birthday was yesterday",
			dob:      time.Now().AddDate(-25, 0, -1),
			expected: 25,
		},
		{
			name:     "Newborn (born today)",
			dob:      time.Now(),
			expected: 0,
		},
		{
			name:     "Person born 1 year ago exactly",
			dob:      time.Now().AddDate(-1, 0, 0),
			expected: 1,
		},
		{
			name:     "Person born 100 years ago",
			dob:      time.Now().AddDate(-100, 0, 0),
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := CalculateAge(tt.dob)
			if age != tt.expected {
				t.Errorf("CalculateAge() = %d, expected %d for DOB %v", age, tt.expected, tt.dob.Format("2006-01-02"))
			}
		})
	}
}

func TestCalculateAge_SpecificDates(t *testing.T) {
	// Test with specific dates to verify edge cases
	now := time.Now()

	tests := []struct {
		name     string
		dob      time.Time
		validate func(age int) bool
		errMsg   string
	}{
		{
			name: "Birthday this month but hasn't occurred yet",
			dob: time.Date(
				now.Year()-20,
				now.Month(),
				now.Day()+5, // 5 days in the future
				0, 0, 0, 0, time.UTC,
			),
			validate: func(age int) bool {
				// Should still be 19 if birthday hasn't occurred
				return age == 19
			},
			errMsg: "Expected age 19 for birthday that hasn't occurred yet this year",
		},
		{
			name: "Birthday this month and has occurred",
			dob: time.Date(
				now.Year()-20,
				now.Month(),
				1, // First of the month (likely already passed)
				0, 0, 0, 0, time.UTC,
			),
			validate: func(age int) bool {
				// If we're past the 1st of the month, age should be 20
				if now.Day() >= 1 {
					return age == 20
				}
				return age == 19
			},
			errMsg: "Age calculation mismatch for birthday earlier this month",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Skip tests with invalid dates
			if tt.dob.After(now) && tt.dob.Year() == now.Year() {
				t.Skip("Skipping test with future date in current year")
			}

			age := CalculateAge(tt.dob)
			if !tt.validate(age) {
				t.Errorf("%s: got age %d for DOB %v", tt.errMsg, age, tt.dob.Format("2006-01-02"))
			}
		})
	}
}

func TestCalculateAge_LeapYear(t *testing.T) {
	// Test leap year birthday (Feb 29)
	// Find a recent leap year
	now := time.Now()
	leapYear := now.Year()
	for leapYear%4 != 0 || (leapYear%100 == 0 && leapYear%400 != 0) {
		leapYear--
	}

	// Person born on Feb 29 of a leap year
	dob := time.Date(leapYear-20, 2, 29, 0, 0, 0, 0, time.UTC)
	age := CalculateAge(dob)

	// The age should be approximately 20 (could be 19 or 20 depending on current date)
	if age < 19 || age > 21 {
		t.Errorf("CalculateAge() = %d for leap year birthday, expected around 20", age)
	}
}

// BenchmarkCalculateAge benchmarks the age calculation function
func BenchmarkCalculateAge(b *testing.B) {
	dob := time.Now().AddDate(-30, 0, 0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CalculateAge(dob)
	}
}

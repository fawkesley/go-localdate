package localdate

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	assert "github.com/stretchr/testify/require"
)

func TestNewLocalDateFromISO(t *testing.T) {
	tests := []struct {
		name         string
		value        string
		expectedErr  error
		expectedDate LocalDate
	}{
		{
			name:         "valid date in september 2023",
			value:        "2023-09-15",
			expectedDate: NewLocalDate(2023, 9, 15),
		},
		{
			name:         "valid date in january 2024",
			value:        "2024-01-02",
			expectedDate: NewLocalDate(2024, 1, 2),
		},

		// error cases
		{
			name:        "empty string",
			value:       "",
			expectedErr: fmt.Errorf("invalid isodate ``, expected YYYY-MM-DD"),
		},
		{
			name:        "invalid iso date",
			value:       "foo",
			expectedErr: fmt.Errorf("invalid isodate `foo`, expected YYYY-MM-DD"),
		},
		{
			name:        "valid iso date with leading characters",
			value:       "12023-09-15",
			expectedErr: fmt.Errorf("invalid isodate `12023-09-15`, expected YYYY-MM-DD"),
		},
		{
			name:        "valid iso date with trailing characters",
			value:       "2023-09-151",
			expectedErr: fmt.Errorf("invalid isodate `2023-09-151`, expected YYYY-MM-DD"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewLocalDateFromISO(test.value)
			if test.expectedErr != nil {
				assert.Equal(t, test.expectedErr, err)
			} else {
				assert.Equal(t, test.expectedDate, got)
			}
		})
	}
}

func TestLocalDate(t *testing.T) {
	t.Run("MarshalJSON() via json.Marshal", func(t *testing.T) {
		t.Run("with date set", func(t *testing.T) {
			ld := NewLocalDate(2019, 6, 25)

			got, err := json.Marshal(ld)
			assert.NoError(t, err)
			assert.Equal(t, `"2019-06-25"`, string(got))
		})

		t.Run("with date not set", func(t *testing.T) {
			ld := LocalDate{}

			got, err := json.Marshal(ld)
			assert.NoError(t, err)
			assert.Equal(t, `null`, string(got))
		})
	})

	t.Run("UnmarshalJSON() via json.Unmarshal", func(t *testing.T) {
		t.Run("from string isodate", func(t *testing.T) {
			from := []byte(`"2024-05-08"`)

			ld := &LocalDate{}

			err := json.Unmarshal(from, ld)
			assert.NoError(t, err)

			assert.Equal(t, false, ld.IsZero())
			assert.Equal(t, "2024-05-08", ld.String())
		})

		t.Run("from null", func(t *testing.T) {
			from := []byte(`null`)

			ld := &LocalDate{}
			err := json.Unmarshal(from, ld)
			assert.NoError(t, err)

			assert.Equal(t, true, ld.IsZero())
		})
	})

	t.Run("Value", func(t *testing.T) {
		t.Run("with date set, returns string isodate", func(t *testing.T) {
			ld := NewLocalDate(2019, 6, 25)

			got, err := ld.Value()
			assert.NoError(t, err)

			if str, ok := got.(string); !ok {
				t.Fatalf("expected return type to be string, got %s: %v", reflect.TypeOf(got), got)
			} else {
				assert.Equal(t, `2019-06-25`, str)
			}
		})

		t.Run("with date not set, returns nil", func(t *testing.T) {
			ld := LocalDate{}

			got, err := ld.Value()
			assert.NoError(t, err)

			if got != nil {
				t.Fatalf("expected nil, got `%v`", got)
			}
		})
	})

	t.Run("Scan()", func(t *testing.T) {
		t.Run("from time.Time", func(t *testing.T) {
			from := time.Date(2024, 05, 8, 0, 0, 0, 0, time.UTC)

			ld := &LocalDate{}

			err := ld.Scan(from)
			assert.NoError(t, err)

			assert.Equal(t, false, ld.IsZero())
			assert.Equal(t, "2024-05-08", ld.String())
		})

		t.Run("from nil", func(t *testing.T) {
			var from interface{} // set from to nil

			ld := &LocalDate{}
			err := ld.Scan(from)
			assert.NoError(t, err)

			assert.Equal(t, true, ld.IsZero())
		})

		t.Run("from string", func(t *testing.T) {
			ld := &LocalDate{}
			err := ld.Scan("2024-05-08")
			assert.NoError(t, err)

			assert.Equal(t, NewLocalDate(2024, 5, 8), *ld)
		})

		t.Run("from []byte", func(t *testing.T) {
			ld := &LocalDate{}
			err := ld.Scan([]byte("2024-05-08"))
			assert.NoError(t, err)

			assert.Equal(t, NewLocalDate(2024, 5, 8), *ld)
		})

		t.Run("from invalid string", func(t *testing.T) {
			for _, from := range []string{"", "foo", "2024-05-08T00:00:00Z", "2024-13-45"} {
				t.Run(from, func(t *testing.T) {
					ld := &LocalDate{}
					err := ld.Scan(from)
					assert.Error(t, err)
				})
			}
		})

		t.Run("from unsupported type", func(t *testing.T) {
			ld := &LocalDate{}
			err := ld.Scan(int64(20240508))
			assert.EqualError(t, err, "can't scan that type: `20240508`")
		})
	})

	t.Run("String()", func(t *testing.T) {
		t.Run("with date set", func(t *testing.T) {
			ld := NewLocalDate(2019, 6, 25)

			got := ld.String()
			assert.Equal(t, `2019-06-25`, got)
		})

		t.Run("with date not set", func(t *testing.T) {
			ld := LocalDate{}

			got := ld.String()
			assert.Equal(t, `LocalDate(nil)`, got)
		})
	})

	t.Run("ISO()", func(t *testing.T) {
		ld := NewLocalDate(2019, 6, 25)

		got := ld.ISO()
		assert.Equal(t, `2019-06-25`, got)
	})

	t.Run("IsZero() and IsNotZero()", func(t *testing.T) {
		ld1 := LocalDate{}
		assert.Equal(t, true, ld1.IsZero())
		assert.Equal(t, false, ld1.IsNotZero())

		ld2 := NewLocalDate(2019, 6, 25)
		assert.Equal(t, false, ld2.IsZero())
		assert.Equal(t, true, ld2.IsNotZero())
	})

	t.Run("Equal()", func(t *testing.T) {
		ld1 := NewLocalDate(2022, 1, 1)
		ld2 := NewLocalDate(2022, 1, 1)
		ld3 := NewLocalDate(2022, 1, 2)

		t.Run("for equal dates", func(t *testing.T) {
			assert.Equal(t, true, ld1.Equal(ld2))
		})

		t.Run("for unequal dates", func(t *testing.T) {
			assert.Equal(t, false, ld1.Equal(ld3))
		})
	})

	t.Run("Sub()", func(t *testing.T) {
		ld := NewLocalDate(2019, 6, 25)

		for _, test := range []struct {
			dateToSubtract LocalDate
			expectedDays   int64
		}{
			{
				dateToSubtract: NewLocalDate(2019, 6, 22),
				expectedDays:   3,
			},
			{
				dateToSubtract: NewLocalDate(2019, 6, 23),
				expectedDays:   2,
			},
			{
				dateToSubtract: NewLocalDate(2019, 6, 24),
				expectedDays:   1,
			},
			{
				dateToSubtract: NewLocalDate(2019, 6, 25),
				expectedDays:   0,
			},
			{
				dateToSubtract: NewLocalDate(2019, 6, 26),
				expectedDays:   -1,
			},
			{
				dateToSubtract: NewLocalDate(2019, 6, 27),
				expectedDays:   -2,
			},
		} {

			t.Run(fmt.Sprintf("Sub(%s)", test.dateToSubtract), func(t *testing.T) {
				got := ld.Sub(test.dateToSubtract)
				assert.Equal(t, test.expectedDays, got)
			})
		}

	})

	t.Run("Before()", func(t *testing.T) {
		ref := NewLocalDate(2019, 6, 25)

		for _, test := range []struct {
			name     string
			other    LocalDate
			expected bool
		}{
			{
				name:     "reference date is the same as other",
				other:    NewLocalDate(2019, 6, 25),
				expected: false,
			},
			{
				name:     "reference date is before other",
				other:    NewLocalDate(2019, 6, 26),
				expected: true,
			},
			{
				name:     "reference date is after other",
				other:    NewLocalDate(2019, 6, 24),
				expected: false,
			},
		} {

			t.Run(test.name, func(t *testing.T) {
				got := ref.Before(test.other)
				assert.Equal(t, test.expected, got)
			})
		}

	})

	t.Run("IsPast()", func(t *testing.T) {
		now := time.Date(2023, 01, 15, 11, 04, 29, 0, time.UTC)

		for _, test := range []struct {
			name     string
			date     LocalDate
			expected bool
		}{
			{
				name:     "relative to `now`, date is today",
				date:     NewLocalDate(2023, 1, 15), // same day as now
				expected: false,
			},
			{
				name:     "relative to `now`, date is tomorrow",
				date:     NewLocalDate(2023, 1, 16),
				expected: false,
			},
			{
				name:     "relative to `now`, date is yesterday",
				date:     NewLocalDate(2023, 1, 14),
				expected: true,
			},
		} {

			t.Run(test.name, func(t *testing.T) {
				got := test.date.IsPast(now)
				assert.Equal(t, test.expected, got)
			})
		}

	})

	t.Run("IsWeekend()", func(t *testing.T) {
		for _, test := range []struct {
			date     LocalDate
			expected bool
		}{
			{date: NewLocalDate(2025, 9, 22), expected: false}, // Monday
			{date: NewLocalDate(2025, 9, 23), expected: false}, // Tuesday
			{date: NewLocalDate(2025, 9, 24), expected: false}, // Wednesday
			{date: NewLocalDate(2025, 9, 25), expected: false}, // Thursday
			{date: NewLocalDate(2025, 9, 26), expected: false}, // Friday
			{date: NewLocalDate(2025, 9, 27), expected: true},  // Saturday
			{date: NewLocalDate(2025, 9, 28), expected: true},  // Sunday
		} {

			t.Run(test.date.Pretty(), func(t *testing.T) {
				got := test.date.IsWeekend()
				assert.Equal(t, test.expected, got)
			})
		}

	})
}

// TestPrettyMonthYear tests the PrettyMonthYear function
func TestPrettyMonthYear(t *testing.T) {
	tests := []struct {
		name     string
		input    LocalDate
		expected string
	}{
		{
			name:     "zero date",
			input:    LocalDate{t: time.Time{}},
			expected: "",
		},
		{
			name:     "valid date",
			input:    NewLocalDate(2019, time.September, 21),
			expected: "September ‘19",
		},
		{
			name:     "start of year",
			input:    NewLocalDate(2000, time.January, 1),
			expected: "January ‘00",
		},
		{
			name:     "end of year",
			input:    NewLocalDate(2099, time.December, 31),
			expected: "December ‘99",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.input.PrettyMonthYear()
			if got != test.expected {
				t.Fatalf("PrettyMonthYear() expected `%s`, got `%s`", test.expected, got)
			}
		})
	}
}

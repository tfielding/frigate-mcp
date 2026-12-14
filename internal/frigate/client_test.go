package frigate

import (
	"strings"
	"testing"
	"time"
)

func TestTimeUnmarshalJSON(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want time.Time
		err  string
	}{
		{in: `null`, want: time.Time{}},
		{in: `""`, want: time.Time{}},
		{in: `1730488200`, want: time.Unix(1730488200, 0)},
		{in: `1730488200.5`, want: time.Unix(1730488200, 500000000)},
		{in: `"2026-11-01T15:00:00Z"`, want: time.Date(2026, 11, 1, 15, 0, 0, 0, time.UTC)},
		{in: `"not a time"`, err: `unexpected time "not a time"`},
	} {
		var got Time
		err := got.UnmarshalJSON([]byte(tc.in))
		if tc.err != "" {
			if err == nil || err.Error() != tc.err {
				t.Errorf("UnmarshalJSON(%s): got %v, want %q", tc.in, err, tc.err)
			}
			continue
		}
		if err != nil || !got.Equal(tc.want) {
			t.Errorf("UnmarshalJSON(%s): got %v, err %v, want %v", tc.in, got.Time, err, tc.want)
		}
	}
}

func TestSubLabelUnmarshalJSON(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{`"person"`, "person"},
		{`["person",0.95]`, "person"}, // older Frigate sent [name, score]
		{`[]`, ""},
		{`{"name":"person"}`, ""},
	} {
		var got SubLabel
		if err := got.UnmarshalJSON([]byte(tc.in)); err != nil {
			t.Fatalf("UnmarshalJSON(%s): %v", tc.in, err)
		}
		if string(got) != tc.want {
			t.Errorf("UnmarshalJSON(%s) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMessage(t *testing.T) {
	long := strings.Repeat("é", 250)
	for _, tc := range []struct{ in, want string }{
		{`{"message":"Login failed"}`, "Login failed"},
		{`{"detail":"extra info"}`, "extra info"},
		{`{"other":true}`, `{"other":true}`}, // neither field: the raw body
		{"  boom  ", "boom"},
		{long, strings.Repeat("é", 200)}, // cut at 200 runes, not bytes
	} {
		if got := message([]byte(tc.in)); got != tc.want {
			t.Errorf("message(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

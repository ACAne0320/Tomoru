package atomicfile

import (
	"errors"
	"io/fs"
	"testing"
)

func TestRetry(t *testing.T) {
	locked := errors.New("locked")
	for _, tc := range []struct {
		name   string
		errs   []error
		calls  int
		result error
	}{
		{"works at once", []error{nil}, 1, nil},
		{"lock that clears", []error{locked, locked, nil}, 3, nil},
		{"lock that stays", []error{locked}, 6, locked},
		{"missing", []error{fs.ErrNotExist}, 1, fs.ErrNotExist},
	} {
		calls := 0
		err := retry(func() error {
			calls++
			return tc.errs[min(calls, len(tc.errs))-1]
		})
		if calls != tc.calls || !errors.Is(err, tc.result) {
			t.Errorf("%s: %d tries, %v; want %d, %v", tc.name, calls, err, tc.calls, tc.result)
		}
	}
}

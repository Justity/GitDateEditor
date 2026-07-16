package repo

import (
	"fmt"
	"time"
)

// gitDateArg converts an RFC3339 timestamp into the "<unix-seconds> <tz>"
// form git expects for GIT_AUTHOR_DATE / GIT_COMMITTER_DATE.
func gitDateArg(rfc3339 string) (string, error) {
	t, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		return "", fmt.Errorf("invalid date %q: %w", rfc3339, err)
	}
	return fmt.Sprintf("%d %s", t.Unix(), t.Format("-0700")), nil
}

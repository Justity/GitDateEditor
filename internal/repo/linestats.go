package repo

import (
	"fmt"
	"strconv"
	"strings"
)

// LineStats returns line-change stats for each of the given commit hashes,
// used by the "distribute proportionally to change size" mode.
func (r *Repo) LineStats(hashes []string) ([]LineStat, error) {
	stats := make([]LineStat, 0, len(hashes))
	for _, h := range hashes {
		out, err := r.git("show", "--numstat", "--format=", h)
		if err != nil {
			return nil, fmt.Errorf("failed to read diff stats for %s: %w", h, err)
		}
		stats = append(stats, LineStat{Hash: h, Insertions: 0, Deletions: 0, Total: 0})
		stat := &stats[len(stats)-1]

		for _, line := range strings.Split(out, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fields := strings.SplitN(line, "\t", 3)
			if len(fields) < 2 {
				continue
			}
			// Binary files report "-" instead of a number; skip those.
			if n, err := strconv.Atoi(fields[0]); err == nil {
				stat.Insertions += n
			}
			if n, err := strconv.Atoi(fields[1]); err == nil {
				stat.Deletions += n
			}
		}
		stat.Total = stat.Insertions + stat.Deletions
	}
	return stats, nil
}

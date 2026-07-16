package repo

import "testing"

func TestGitDateArg(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{
			name: "positive offset",
			in:   "2024-03-15T09:30:00+02:00",
			want: "1710487800 +0200",
		},
		{
			name: "negative offset",
			in:   "2024-03-15T09:30:00-05:00",
			want: "1710513000 -0500",
		},
		{
			name: "utc",
			in:   "2024-03-15T09:30:00Z",
			want: "1710495000 +0000",
		},
		{
			name:    "invalid input",
			in:      "not-a-date",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := gitDateArg(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("gitDateArg(%q): expected error, got nil", tc.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("gitDateArg(%q): unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("gitDateArg(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

package scheduler

import "testing"

func TestTimeToFinish(t *testing.T) {
	tests := []struct {
		name   string
		paths  []int
		trains int
		want   int
	}{
		{
			name:   "no paths",
			paths:  nil,
			trains: 10,
			want:   -1,
		},
		{
			name:   "single train single path",
			paths:  []int{3},
			trains: 1,
			want:   3,
		},
		{
			name:   "single path multiple trains",
			paths:  []int{3},
			trains: 4,
			want:   6,
		},
		{
			name:   "equal length paths",
			paths:  []int{3, 3},
			trains: 4,
			want:   4,
		},
		{
			name:   "long path does not subtract capacity before it opens",
			paths:  []int{1, 10},
			trains: 2,
			want:   2,
		},
		{
			name:   "short path can finish all trains before long path opens",
			paths:  []int{2, 5},
			trains: 3,
			want:   4,
		},
		{
			name:   "long path contributes at earliest useful turn",
			paths:  []int{2, 5},
			trains: 4,
			want:   5,
		},
		{
			name:   "mixed path lengths",
			paths:  []int{8, 3, 5},
			trains: 10,
			want:   8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MinimumFinishTime(tt.paths, tt.trains)
			if got != tt.want {
				t.Fatalf("timeToFinish(%v, %d) = %d, want %d", tt.paths, tt.trains, got, tt.want)
			}
		})
	}
}

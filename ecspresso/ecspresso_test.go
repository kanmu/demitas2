package ecspresso

import "testing"

func TestFindTaskIdFromLog(t *testing.T) {
	tests := []struct {
		name string
		log  string
		want string
	}{
		{
			name: "v2.8",
			log:  "2025-06-17T13:00:00.000+09:00 [INFO] [/cluster] waiting for task until running [task_id:78731290b2b54112b01b56f175a96bde]",
			want: "78731290b2b54112b01b56f175a96bde",
		},
		{
			name: "v3 running",
			log:  "2026-12-17T13:12:21.778+09:00 [INFO] [/vandle-prd] waiting for tasks [until:running] [task_ids:[78731290b2b54112b01b56f175a96bde]]",
			want: "78731290b2b54112b01b56f175a96bde",
		},
		{
			name: "v3 stopped",
			log:  "2026-12-17T13:12:21.778+09:00 [INFO] [/vandle-prd] waiting for tasks [until:stopped] [task_ids:[78731290b2b54112b01b56f175a96bde]]",
			want: "78731290b2b54112b01b56f175a96bde",
		},
		{
			name: "not found",
			log:  "Run task completed!",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findTaskIdFromLog(tt.log); got != tt.want {
				t.Errorf("findTaskIdFromLog() = %q, want %q", got, tt.want)
			}
		})
	}
}

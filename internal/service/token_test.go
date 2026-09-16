package service

import "testing"

func TestTokenServiceGroupsClaim(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		groups   []string
		want     string
		wantEmit bool
	}{
		{name: "single group", groups: []string{"customer"}, want: "customer", wantEmit: true},
		{name: "multiple groups", groups: []string{"customer", "admin"}, want: "customer,admin", wantEmit: true},
		{name: "preserves order", groups: []string{"operations", "customer", "admin"}, want: "operations,customer,admin", wantEmit: true},
		{name: "empty groups", groups: []string{}, want: "", wantEmit: false},
		{name: "nil groups", groups: nil, want: "", wantEmit: false},
		{name: "does not normalize", groups: []string{" admin ", "admin", ""}, want: " admin ,admin,", wantEmit: true},
	}

	svc := NewTokenService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, emit := svc.GroupsClaim(tt.groups)
			if got != tt.want {
				t.Fatalf("GroupsClaim() value = %q, want %q", got, tt.want)
			}
			if emit != tt.wantEmit {
				t.Fatalf("GroupsClaim() emit = %v, want %v", emit, tt.wantEmit)
			}
		})
	}
}

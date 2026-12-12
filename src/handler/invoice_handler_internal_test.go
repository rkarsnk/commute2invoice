package handler

import "testing"

func TestBillingTargetOrDefault(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "未指定なら客先", input: "", want: "客先"},
		{name: "客先指定はそのまま", input: "客先", want: "客先"},
		{name: "自社指定はそのまま", input: "自社", want: "自社"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := billingTargetOrDefault(test.input); got != test.want {
				t.Fatalf("billingTargetOrDefault(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

package calc

import "testing"

func TestEval(t *testing.T) {
	tests := []struct {
		op      string
		a, b    float64
		want    float64
		wantErr bool
	}{
		{"add", 2, 3, 5, false},
		{"sub", 5, 3, 2, false},
		{"mul", 4, 3, 12, false},
		{"div", 9, 3, 3, false},
		{"div", 1, 0, 0, true},
		{"pow", 2, 3, 0, true},
	}
	for _, tt := range tests {
		got, err := Eval(tt.op, tt.a, tt.b)
		if (err != nil) != tt.wantErr {
			t.Errorf("Eval(%q,%v,%v) err=%v, wantErr=%v", tt.op, tt.a, tt.b, err, tt.wantErr)
			continue
		}
		if err == nil && got != tt.want {
			t.Errorf("Eval(%q,%v,%v) = %v, want %v", tt.op, tt.a, tt.b, got, tt.want)
		}
	}
}

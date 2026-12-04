package version

import "testing"

func TestGet(t *testing.T) {
	t.Run("default value", func(t *testing.T) {
		orig := BuildVersion
		t.Cleanup(func() { BuildVersion = orig })

		if got := Get(); got != "dev" {
			t.Fatalf("Get() = %q, want %q", got, "dev")
		}
	})

	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "explicit tag", raw: "v0.1.0", want: "v0.1.0"},
		{name: "trimmed value", raw: "  v0.2.0 \t", want: "v0.2.0"},
		{name: "empty string", raw: "", want: "dev"},
		{name: "spaces only", raw: "   ", want: "dev"},
		{name: "tabs and newlines", raw: "\t\n", want: "dev"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := BuildVersion
			t.Cleanup(func() { BuildVersion = orig })

			BuildVersion = tc.raw
			if got := Get(); got != tc.want {
				t.Fatalf("Get() = %q, want %q", got, tc.want)
			}
		})
	}
}

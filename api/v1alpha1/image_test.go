package v1alpha1

import (
	"encoding/json"
	"testing"
)

func TestImageVersionField(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{`{"kubedoopVersion":"0.5.0"}`, "0.5.0"},
		{`{"koobdoopVersion":"0.4.0"}`, ""},
	} {
		var image ImageSpec
		if err := json.Unmarshal([]byte(tc.raw), &image); err != nil {
			t.Fatal(err)
		}
		if got := image.toCommonsImage().KubedoopVersion; got != tc.want {
			t.Fatalf("%s mapped to %q", tc.raw, got)
		}
		data, err := json.Marshal(image)
		if err != nil {
			t.Fatal(err)
		}
		if tc.want != "" && string(data) != tc.raw {
			t.Fatalf("unexpected wire format %s", data)
		}
	}
}

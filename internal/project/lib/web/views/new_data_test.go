package views

import "testing"

func TestData(t *testing.T) {
	d := NewData(View{
		Name: "name",
		Props: map[string]any{
			"key": "value",
		},
	})
	if d.Props.(map[string]any)["key"] != "value" {
		t.Fatal("key should be value")
	}
}

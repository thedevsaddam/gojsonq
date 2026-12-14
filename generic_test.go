package gojsonq

import (
	"testing"
)

func TestAsGeneric(t *testing.T) {
	type user struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	got, err := As[user](NewResult(map[string]interface{}{
		"name": "Ada",
		"age":  float64(36),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got != (user{Name: "Ada", Age: 36}) {
		t.Fatalf("unexpected result: %#v", got)
	}

	exact := []string{"one"}
	gotSlice, err := As[[]string](NewResult(exact))
	if err != nil {
		t.Fatal(err)
	}
	gotSlice[0] = "changed"
	if exact[0] != "changed" {
		t.Fatal("an exact type result should be returned without a copy")
	}
}

func TestGetGeneric(t *testing.T) {
	type user struct {
		Name string `json:"name"`
	}
	got, err := Get[[]user](New().FromString(`{"users":[{"name":"Ada"}]}`).From("users"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "Ada" {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestAsGenericErrors(t *testing.T) {
	if _, err := As[string](nil); err == nil {
		t.Fatal("expected an error for a nil result")
	}
	if _, err := As[int](NewResult("not a number")); err == nil {
		t.Fatal("expected a type conversion error")
	}
	if _, err := Get[int](nil); err == nil {
		t.Fatal("expected an error for a nil query")
	}

	query := New().FromString(`[{"name":"Ada"}]`).Where("name", "invalid", "Ada")
	if _, err := Get[map[string]interface{}](query); err == nil {
		t.Fatal("expected query errors to be returned")
	}
}

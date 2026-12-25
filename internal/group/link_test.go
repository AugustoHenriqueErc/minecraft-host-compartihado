package group

import "testing"

func TestLink(t *testing.T) {
	k, err := ParseLink("minehost://group/demo/a-b")
	if err != nil || k.ProjectID != "demo" || k.GroupID != "a-b" {
		t.Fatal(k, err)
	}
	for _, v := range []string{"https://group/demo/a", "minehost://group/demo/a?role=ADMIN", "minehost://group/demo/a#x", "minehost://group/demo/a/b", "minehost://group/demo/%2F", "minehost://group//a", "minehost://user@group/demo/a", "minehost://group/demo/.."} {
		if _, err := ParseLink(v); err == nil {
			t.Fatal("link inválido aceito")
		}
	}
}

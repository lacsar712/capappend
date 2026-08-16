package grow_test

import (
	"testing"

	"example.com/capappend/internal/grow"
)

func TestExtendDoesNotClobberAlias(t *testing.T) {
	base := make([]int, 2, 4)
	base[0], base[1] = 1, 2
	a := base[:2]
	b := grow.Extend(a, 3)
	b[0] = 9
	if a[0] != 1 {
		t.Fatalf("alias write-through: a=%v b=%v", a, b)
	}
	if len(b) != 3 || b[2] != 3 {
		t.Fatalf("b=%v", b)
	}
}

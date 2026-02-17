package main

import (
	"math"
	"testing"
)

func TestSolveUAT(t *testing.T) {
	// u=10, a=9.8, t=5 → v=59, s=172.5
	given := map[string]bool{"u": true, "v": false, "a": true, "t": true, "s": false}
	u, v, a, tt, s, ok, errMsg := solve(10, 0, 9.8, 5, 0, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 10)
	assertClose(t, "v", v, 59)
	assertClose(t, "a", a, 9.8)
	assertClose(t, "t", tt, 5)
	assertClose(t, "s", s, 172.5)
}

func TestSolveUVS(t *testing.T) {
	// u=0, v=20, s=100 → a=2, t=10
	given := map[string]bool{"u": true, "v": true, "a": false, "t": false, "s": true}
	u, v, a, tt, s, ok, errMsg := solve(0, 20, 0, 0, 100, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 0)
	assertClose(t, "v", v, 20)
	assertClose(t, "a", a, 2)
	assertClose(t, "t", tt, 10)
	assertClose(t, "s", s, 100)
}

func TestSolveVAT(t *testing.T) {
	// v=59, a=9.8, t=5 → u=10, s=172.5
	given := map[string]bool{"u": false, "v": true, "a": true, "t": true, "s": false}
	u, v, a, tt, s, ok, errMsg := solve(0, 59, 9.8, 5, 0, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 10)
	assertClose(t, "v", v, 59)
	assertClose(t, "a", a, 9.8)
	assertClose(t, "t", tt, 5)
	assertClose(t, "s", s, 172.5)
}

func TestSolveUAS(t *testing.T) {
	// u=10, a=9.8, s=172.5 → v=59, t=5
	given := map[string]bool{"u": true, "v": false, "a": true, "t": false, "s": true}
	u, v, a, tt, s, ok, errMsg := solve(10, 0, 9.8, 0, 172.5, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 10)
	assertClose(t, "v", v, 59)
	assertClose(t, "a", a, 9.8)
	assertClose(t, "t", tt, 5)
	assertClose(t, "s", s, 172.5)
}

func TestSolveUVT(t *testing.T) {
	// u=10, v=59, t=5 → a=9.8, s=172.5
	given := map[string]bool{"u": true, "v": true, "a": false, "t": true, "s": false}
	u, v, a, tt, s, ok, errMsg := solve(10, 59, 0, 5, 0, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 10)
	assertClose(t, "v", v, 59)
	assertClose(t, "a", a, 9.8)
	assertClose(t, "t", tt, 5)
	assertClose(t, "s", s, 172.5)
}

func TestSolveVAS(t *testing.T) {
	// v=59, a=9.8, s=172.5 → u=10, t=5
	given := map[string]bool{"u": false, "v": true, "a": true, "t": false, "s": true}
	u, v, a, tt, s, ok, errMsg := solve(0, 59, 9.8, 0, 172.5, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 10)
	assertClose(t, "v", v, 59)
	assertClose(t, "a", a, 9.8)
	assertClose(t, "t", tt, 5)
	assertClose(t, "s", s, 172.5)
}

func TestSolveFreeFall(t *testing.T) {
	// 自由落下: u=0, a=9.8, t=3 → v=29.4, s=44.1
	given := map[string]bool{"u": true, "v": false, "a": true, "t": true, "s": false}
	u, v, a, tt, s, ok, errMsg := solve(0, 0, 9.8, 3, 0, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 0)
	assertClose(t, "v", v, 29.4)
	assertClose(t, "a", a, 9.8)
	assertClose(t, "t", tt, 3)
	assertClose(t, "s", s, 44.1)
}

func TestSolveDeceleration(t *testing.T) {
	// 減速: u=30, a=-5, t=4 → v=10, s=80
	given := map[string]bool{"u": true, "v": false, "a": true, "t": true, "s": false}
	u, v, a, tt, s, ok, errMsg := solve(30, 0, -5, 4, 0, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 30)
	assertClose(t, "v", v, 10)
	assertClose(t, "a", a, -5)
	assertClose(t, "t", tt, 4)
	assertClose(t, "s", s, 80)
}

func TestSolveAllFiveGiven(t *testing.T) {
	// 5つ全部与える（整合性チェック）
	given := map[string]bool{"u": true, "v": true, "a": true, "t": true, "s": true}
	u, v, a, tt, s, ok, errMsg := solve(10, 59, 9.8, 5, 172.5, given)
	if !ok {
		t.Fatalf("solve failed: %s", errMsg)
	}
	assertClose(t, "u", u, 10)
	assertClose(t, "v", v, 59)
	assertClose(t, "a", a, 9.8)
	assertClose(t, "t", tt, 5)
	assertClose(t, "s", s, 172.5)
}

func TestSolveInsufficientVars(t *testing.T) {
	// 2つだけ → 解けない
	given := map[string]bool{"u": true, "v": false, "a": true, "t": false, "s": false}
	_, _, _, _, _, ok, _ := solve(10, 0, 9.8, 0, 0, given)
	if ok {
		t.Fatal("expected failure with only 2 variables")
	}
}

func TestEquationsConsistency(t *testing.T) {
	// 全公式の整合性チェック
	u, a, tt := 10.0, 9.8, 5.0
	v := u + a*tt
	s := u*tt + 0.5*a*tt*tt

	// ① v = u + at
	assertClose(t, "eq1", v, u+a*tt)
	// ② s = ut + ½at²
	assertClose(t, "eq2", s, u*tt+0.5*a*tt*tt)
	// ③ s = vt - ½at²
	assertClose(t, "eq3", s, v*tt-0.5*a*tt*tt)
	// ④ v² = u² + 2as
	assertClose(t, "eq4", v*v, u*u+2*a*s)
	// ⑤ s = ½(u+v)t
	assertClose(t, "eq5", s, 0.5*(u+v)*tt)
}

func assertClose(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-4 {
		t.Errorf("%s: got %.6f, want %.6f", name, got, want)
	}
}

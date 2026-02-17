package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
)

func main() {
	kinematics := flag.NewFlagSet("kinematics", flag.ExitOnError)

	uPtr := kinematics.Float64("u", math.NaN(), "初速度 u [m/s]")
	vPtr := kinematics.Float64("v", math.NaN(), "終速度 v [m/s]")
	aPtr := kinematics.Float64("a", math.NaN(), "加速度 a [m/s²]")
	tPtr := kinematics.Float64("t", math.NaN(), "時間 t [s]")
	sPtr := kinematics.Float64("s", math.NaN(), "変位 s [m]")

	if len(os.Args) < 2 || os.Args[1] != "kinematics" {
		printUsage()
		os.Exit(1)
	}

	if err := kinematics.Parse(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "エラー: %v\n", err)
		os.Exit(1)
	}

	u, v, a, t, s := *uPtr, *vPtr, *aPtr, *tPtr, *sPtr

	given := map[string]bool{
		"u": !math.IsNaN(u),
		"v": !math.IsNaN(v),
		"a": !math.IsNaN(a),
		"t": !math.IsNaN(t),
		"s": !math.IsNaN(s),
	}

	count := 0
	for _, ok := range given {
		if ok {
			count++
		}
	}

	if count < 3 {
		fmt.Fprintf(os.Stderr, "エラー: 最低3つの変数を指定してください（現在 %d 個）\n", count)
		fmt.Fprintf(os.Stderr, "使用可能: --u, --v, --a, --t, --s\n")
		os.Exit(1)
	}

	var solved bool
	var errMsg string
	u, v, a, t, s, solved, errMsg = solve(u, v, a, t, s, given)
	if !solved {
		fmt.Fprintf(os.Stderr, "エラー: %s\n", errMsg)
		os.Exit(1)
	}

	printResults(u, v, a, t, s)
	printEquations(u, v, a, t, s)
}

func solve(u, v, a, t, s float64, given map[string]bool) (float64, float64, float64, float64, float64, bool, string) {
	has := func(keys ...string) bool {
		for _, k := range keys {
			if !given[k] {
				return false
			}
		}
		return true
	}

	// 既知3変数から未知2変数を求める
	for i := 0; i < 3; i++ {
		if !given["v"] && has("u", "a", "t") {
			v = u + a*t
			given["v"] = true
		}
		if !given["s"] && has("u", "a", "t") {
			s = u*t + 0.5*a*t*t
			given["s"] = true
		}
		if !given["s"] && has("u", "v", "t") {
			s = 0.5 * (u + v) * t
			given["s"] = true
		}
		if !given["v"] && has("u", "a", "s") {
			v2 := u*u + 2*a*s
			if v2 < 0 {
				return 0, 0, 0, 0, 0, false, "v² < 0: 物理的に不可能な条件です"
			}
			v = math.Sqrt(v2)
			given["v"] = true
		}
		if !given["u"] && has("v", "a", "t") {
			u = v - a*t
			given["u"] = true
		}
		if !given["a"] && has("u", "v", "t") {
			if t == 0 {
				return 0, 0, 0, 0, 0, false, "t=0 では加速度を求められません"
			}
			a = (v - u) / t
			given["a"] = true
		}
		if !given["t"] && has("u", "v", "a") {
			if a == 0 {
				if u == v {
					return 0, 0, 0, 0, 0, false, "a=0 かつ u=v: 時間を一意に決定できません"
				}
				return 0, 0, 0, 0, 0, false, "a=0 かつ u≠v: 物理的に不可能な条件です"
			}
			t = (v - u) / a
			given["t"] = true
		}
		if !given["u"] && has("s", "a", "t") {
			if t == 0 {
				return 0, 0, 0, 0, 0, false, "t=0 では初速度を求められません"
			}
			u = (s - 0.5*a*t*t) / t
			given["u"] = true
		}
		if !given["a"] && has("u", "s", "t") {
			if t == 0 {
				return 0, 0, 0, 0, 0, false, "t=0 では加速度を求められません"
			}
			a = 2 * (s - u*t) / (t * t)
			given["a"] = true
		}
		if !given["t"] && has("u", "a", "s") {
			// s = ut + ½at² → ½at² + ut - s = 0
			if a == 0 {
				if u == 0 {
					if s == 0 {
						return 0, 0, 0, 0, 0, false, "全てゼロ: 時間を一意に決定できません"
					}
					return 0, 0, 0, 0, 0, false, "u=0, a=0, s≠0: 物理的に不可能な条件です"
				}
				t = s / u
				given["t"] = true
			} else {
				disc := u*u + 2*a*s
				if disc < 0 {
					return 0, 0, 0, 0, 0, false, "判別式 < 0: 物理的に不可能な条件です"
				}
				t1 := (-u + math.Sqrt(disc)) / a
				t2 := (-u - math.Sqrt(disc)) / a
				if t1 >= 0 && t2 >= 0 {
					t = math.Min(t1, t2)
				} else if t1 >= 0 {
					t = t1
				} else if t2 >= 0 {
					t = t2
				} else {
					return 0, 0, 0, 0, 0, false, "t < 0: 物理的に不可能な条件です"
				}
				given["t"] = true
			}
		}
		if !given["a"] && has("u", "v", "s") {
			// v² = u² + 2as → a = (v²-u²)/(2s)
			if s == 0 {
				if v == u {
					a = 0
				} else {
					return 0, 0, 0, 0, 0, false, "s=0 かつ u≠v: 物理的に不可能な条件です"
				}
			} else {
				a = (v*v - u*u) / (2 * s)
			}
			given["a"] = true
		}
		if !given["t"] && has("u", "v", "s") {
			// s = ½(u+v)t → t = 2s/(u+v)
			sum := u + v
			if sum == 0 {
				if s == 0 {
					return 0, 0, 0, 0, 0, false, "u+v=0 かつ s=0: 時間を一意に決定できません"
				}
				return 0, 0, 0, 0, 0, false, "u+v=0 かつ s≠0: 物理的に不可能な条件です"
			}
			t = 2 * s / sum
			given["t"] = true
		}
		if !given["s"] && has("v", "a", "t") {
			s = v*t - 0.5*a*t*t
			given["s"] = true
		}
		if !given["u"] && has("v", "a", "s") {
			u2 := v*v - 2*a*s
			if u2 < 0 {
				return 0, 0, 0, 0, 0, false, "u² < 0: 物理的に不可能な条件です"
			}
			u = math.Sqrt(u2)
			given["u"] = true
		}
	}

	allSolved := given["u"] && given["v"] && given["a"] && given["t"] && given["s"]
	if !allSolved {
		missing := []string{}
		for _, k := range []string{"u", "v", "a", "t", "s"} {
			if !given[k] {
				missing = append(missing, k)
			}
		}
		return 0, 0, 0, 0, 0, false, fmt.Sprintf("未知変数 [%s] を解けませんでした", strings.Join(missing, ", "))
	}

	return u, v, a, t, s, true, ""
}

func printResults(u, v, a, t, s float64) {
	avg := 0.0
	if t != 0 {
		avg = s / t
	} else {
		avg = (u + v) / 2
	}

	fmt.Println("╔══════════════════════════════════════════════════╗")
	fmt.Println("║       等加速度直線運動 — 計算結果                ║")
	fmt.Println("╠══════════════════════════════════════════════════╣")
	fmt.Printf("║  初速度   u  = %12.4f  m/s                 ║\n", u)
	fmt.Printf("║  終速度   v  = %12.4f  m/s                 ║\n", v)
	fmt.Printf("║  加速度   a  = %12.4f  m/s²                ║\n", a)
	fmt.Printf("║  時間     t  = %12.4f  s                   ║\n", t)
	fmt.Printf("║  変位     s  = %12.4f  m                   ║\n", s)
	fmt.Printf("║  平均速度 v̄  = %12.4f  m/s                 ║\n", avg)
	fmt.Println("╚══════════════════════════════════════════════════╝")
}

func printEquations(u, v, a, t, s float64) {
	avg := (u + v) / 2

	fmt.Println()
	fmt.Println("── 等加速度直線運動の5公式 検証 ──")
	fmt.Println()

	// 1) v = u + at
	lhs1 := v
	rhs1 := u + a*t
	check1 := checkMark(lhs1, rhs1)
	fmt.Printf("  ① v = u + at\n")
	fmt.Printf("     %s  %.4f = %.4f + %.4f × %.4f = %.4f\n", check1, lhs1, u, a, t, rhs1)
	fmt.Println()

	// 2) s = ut + ½at²
	lhs2 := s
	rhs2 := u*t + 0.5*a*t*t
	check2 := checkMark(lhs2, rhs2)
	fmt.Printf("  ② s = ut + ½at²\n")
	fmt.Printf("     %s  %.4f = %.4f × %.4f + 0.5 × %.4f × %.4f² = %.4f\n", check2, lhs2, u, t, a, t, rhs2)
	fmt.Println()

	// 3) s = vt - ½at²
	lhs3 := s
	rhs3 := v*t - 0.5*a*t*t
	check3 := checkMark(lhs3, rhs3)
	fmt.Printf("  ③ s = vt - ½at²\n")
	fmt.Printf("     %s  %.4f = %.4f × %.4f - 0.5 × %.4f × %.4f² = %.4f\n", check3, lhs3, v, t, a, t, rhs3)
	fmt.Println()

	// 4) v² = u² + 2as
	lhs4 := v * v
	rhs4 := u*u + 2*a*s
	check4 := checkMark(lhs4, rhs4)
	fmt.Printf("  ④ v² = u² + 2as\n")
	fmt.Printf("     %s  %.4f = %.4f + 2 × %.4f × %.4f = %.4f\n", check4, lhs4, u*u, a, s, rhs4)
	fmt.Println()

	// 5) s = ½(u+v)t
	lhs5 := s
	rhs5 := 0.5 * (u + v) * t
	check5 := checkMark(lhs5, rhs5)
	fmt.Printf("  ⑤ s = ½(u+v)t\n")
	fmt.Printf("     %s  %.4f = 0.5 × (%.4f + %.4f) × %.4f = %.4f\n", check5, lhs5, u, v, t, rhs5)
	fmt.Println()

	fmt.Printf("  平均速度 v̄ = ½(u+v) = %.4f m/s\n", avg)
}

func checkMark(lhs, rhs float64) string {
	if math.Abs(lhs-rhs) < 1e-6 {
		return "[OK]"
	}
	return "[NG]"
}

func printUsage() {
	fmt.Println("kinematicsphys - 等加速度直線運動の計算ツール")
	fmt.Println()
	fmt.Println("使い方:")
	fmt.Println("  kinematicsphys kinematics --u=<初速度> --a=<加速度> --t=<時間>")
	fmt.Println()
	fmt.Println("オプション (5つのうち3つ以上を指定):")
	fmt.Println("  --u  初速度 [m/s]")
	fmt.Println("  --v  終速度 [m/s]")
	fmt.Println("  --a  加速度 [m/s²]")
	fmt.Println("  --t  時間 [s]")
	fmt.Println("  --s  変位 [m]")
	fmt.Println()
	fmt.Println("例:")
	fmt.Println("  kinematicsphys kinematics --u=10 --a=9.8 --t=5")
	fmt.Println("  kinematicsphys kinematics --u=0 --v=20 --s=100")
}

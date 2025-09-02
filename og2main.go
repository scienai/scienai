package main

/*
	rule var name:seIdent val:seInt|seFloat|seString {
		env.set(name.String(), val)
	}

	rule var name:seIdent val:seExpr {
		env.set(name.String(), val.Exec())
	}

	rule sin(seInt|seFloat) {
		return go.math.Sin(right[0])
	}

	rule (seInt|seFloat)! {
		return go.math.Sin(right[0])
	}

	rule (seInt|seFloat)! {
		return go.math.Sin(right[0])
	}

	rule (seInt|seFloat)+(seInt|seFloat) {
		return go.math.Sin(right[0])
	}

var aa 1
var bb 2
var cc aa+bb
sin(34)
*/
// func Test_seAdd01(t *testing.T) {
// 	el, er := baseValueExprParse([]byte(`
// 34+94*2-2
// `), 0)
// 	if er != nil {
// 		panic(er)
// 	} else {
// 		el.PrintTree()
// 		fmt.Println(el.String())
// 	}
// 	pq(ts(el), el, el.TypeName())
// 	pq("el.Exec().String()", el.Exec().String())
// 	ck(el.Exec().String() == "128")
// }

func Test_seParse01() {
	el := seParse([]byte(`
	34+94*2/4-5
	`))
	el.PrintTree()
	rl := el.Exec().String()
	pq("rl", rl)
	ck(rl == "76")
}

func Test_seParse02() {
	el := seParse([]byte(`
	34+92/(7**2-8%5)
	`))
	el.PrintTree()
	rl := el.Exec().String()
	pq("rl", rl)
	ck(rl == "36")
}

func Test_seParse03() {
	el := seParse([]byte(`
	34+92-7+2-8+5
	`))
	el.PrintTree()
	rl := el.Exec().String()
	pq("rl", rl)
	ck(rl == "118")
}

func Test_seParse04() {
	el := seParse([]byte(`
	34*92/7*2-8+5-34
	`))
	el.PrintTree()
	rl := el.Exec().String()
	pq("rl", rl, ts(rl))
	ck(rl == "856.714285714286")
}

func Test_seParse05() {
	el := seParse([]byte(`
	34-3*((2-8)*2+5)-38
	`))
	el.PrintTree()
	rl := el.Exec().String()
	pq("rl", rl, ts(rl))
	ck(rl == "17")
}

func Test_seParse06() {
	el := seParse([]byte(`
	34-3*((2-8)*2+5)+(33-8*(2+6)*9)-38
	`))
	el.PrintTree()
	rl := el.Exec().String()
	pq("rl", rl, ts(rl))
	ck(rl == "-526")
}

func Test_seParse07() {
	el := seParse([]byte(`
	2*sin(1.7)-1
	`))
	el.PrintTree()
	rl := el.Exec().String()
	pq("rl", rl, ts(rl))
	ck(rl == "0.98332962090494")
}

func Test_seParse08() {
	el := seParse([]byte(`
	2*-2
	`))
	el.PrintTree()
	rl := el.Exec().String()
	pq("rl", rl, ts(rl))
	ck(rl == "-4")
}

func main() {
	Test_seParse01()
	Test_seParse02()
	Test_seParse03()
	Test_seParse04()
	Test_seParse05()
	Test_seParse06()
	Test_seParse07()
	Test_seParse08()
}

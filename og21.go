/*
1.一个解析是包或者多句: 句是行是函数定义构成, 行有执行函数,执行函数就基础表达式构成.
定义例子:表达式:

	3 + 3
	sin(23434)
	3+^343
	99!
	34*-343
	3**3
	aa:=22==44?66
	aa:=22==44 dkkdf? 66
	aa:={}=={} dkkdf? {}
	多个复合的函数单行表达式:
		a:=34-3*7/34-3
*/
package main

import (
	"math"
)

var seParseRule = [][]string{
	[]string{"", "seInt", "seByte", "seUChar", "seFloat"},
}

// 需要一个有时间,有空间,有关系链接, 食物时间线的一个数据库;
var sePriority = [][]string{}

var sePrioritym = make(map[string]int)

var seLParam = [][]string{
	[]string{"**", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"mulmul", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"%", "seInt", "seByte", "seUChar"},
	[]string{"rem", "seInt", "seByte", "seUChar"},
	[]string{"*", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"mul", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"/", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"quo", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"+", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"add", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"-", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"sub", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"^", "seInt", "seByte", "seUChar"},
	[]string{"xor", "seInt", "seByte", "seUChar"},
	[]string{"&", "seInt", "seByte", "seUChar"},
	[]string{"and", "seInt", "seByte", "seUChar"},
	[]string{"&^", "seInt", "seByte", "seUChar"},
	[]string{"andxor", "seInt", "seByte", "seUChar"},
	[]string{"|", "seInt", "seByte", "seUChar"},
	[]string{"or", "seInt", "seByte", "seUChar"},
	[]string{"<<", "seInt", "seByte", "seUChar"},
	[]string{"shl", "seInt", "seByte", "seUChar"},
	[]string{">>", "seInt", "seByte", "seUChar"},
	[]string{"shr", "seInt", "seByte", "seUChar"},
	[]string{"<", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"less", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"<=", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"lesseq", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{">", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"greater", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{">=", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"greatereq", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"==", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes", "seBool"},
	[]string{"equal", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes", "seBool"},
	[]string{"!=", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes", "seBool"},
	[]string{"notequal", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes", "seBool"},
	[]string{"!", "seBool"},
	[]string{"lonot", "seBool"},
	[]string{"&&", "seBool"},
	[]string{"loand", "seBool"},
	[]string{"||", "seBool"},
	[]string{"loor", "seBool"},
	[]string{":=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"define", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"assign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"+=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"addassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"-=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"subassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"*=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"mulassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"/=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"quoassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"%=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"remassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"&=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"andassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"|=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"orassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"^=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"xorassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"<<=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"shlassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{">>=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"shrassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"&^=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"andxorassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
}

var seRParam = [][]string{
	[]string{"**", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"mulmul", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"%", "seInt", "seByte", "seUChar"},
	[]string{"rem", "seInt", "seByte", "seUChar"},
	[]string{"*", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"mul", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"/", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"quo", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"+", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"add", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"-", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"sub", "seInt", "seByte", "seUChar", "seFloat"},
	[]string{"^", "seInt", "seByte", "seUChar"},
	[]string{"xor", "seInt", "seByte", "seUChar"},
	[]string{"&", "seInt", "seByte", "seUChar"},
	[]string{"and", "seInt", "seByte", "seUChar"},
	[]string{"&^", "seInt", "seByte", "seUChar"},
	[]string{"andxor", "seInt", "seByte", "seUChar"},
	[]string{"|", "seInt", "seByte", "seUChar"},
	[]string{"or", "seInt", "seByte", "seUChar"},
	[]string{"<<", "seInt", "seByte", "seUChar"},
	[]string{"shl", "seInt", "seByte", "seUChar"},
	[]string{">>", "seInt", "seByte", "seUChar"},
	[]string{"shr", "seInt", "seByte", "seUChar"},
	[]string{"<", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"less", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"<=", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"lesseq", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{">", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"greater", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{">=", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"greatereq", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes"},
	[]string{"==", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes", "seBool"},
	[]string{"equal", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes", "seBool"},
	[]string{"!=", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes", "seBool"},
	[]string{"notequal", "seInt", "seByte", "seUChar", "seFloat", "seString", "seBytes", "seBool"},
	[]string{"!", "seBool"},
	[]string{"lonot", "seBool"},
	[]string{"&&", "seBool"},
	[]string{"loand", "seBool"},
	[]string{"||", "seBool"},
	[]string{"loor", "seBool"},
	[]string{":=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"define", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"assign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"+=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"addassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"-=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"subassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"*=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"mulassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"/=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"quoassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"%=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"remassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"&=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"andassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"|=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"orassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"^=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"xorassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"<<=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"shlassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{">>=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"shrassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"&^=", "seInt", "seByte", "seUChar", "seFloat", "seString"},
	[]string{"andxorassign", "seInt", "seByte", "seUChar", "seFloat", "seString"},
}

type seOpFuncParam struct {
	Name  string
	Types []string
	Value any
	a     any
	value []CodeChar
}

func (e *seOpFuncParam) Int() int64 {
	if e.a != nil {
		switch e.a.(type) {
		case int64:
			return e.a.(int64)
		case float64:
			return int64(e.a.(float64))
		case rune:
			return int64(e.a.(rune))
		case byte:
			return int64(e.a.(byte))
		case string:
			return sd(e.a.(string))
		case []byte:
			return zd(e.a.([]byte))
		default:
			E("type error")
			return 0
		}
	} else {
		return sd(s(e.value))
	}
}
func (e *seOpFuncParam) Float() float64 {
	if e.a != nil {
		switch e.a.(type) {
		case int64:
			return float64(e.a.(int64))
		case float64:
			return float64(e.a.(float64))
		case rune:
			return float64(e.a.(rune))
		case byte:
			return float64(e.a.(byte))
		case string:
			return sf(e.a.(string))
		case []byte:
			return zf(e.a.([]byte))
		default:
			E("type error")
			return 0
		}
	} else {
		return sf(s(e.value))
	}
}
func (e *seOpFuncParam) Str() string {
	if e.a != nil {
		switch e.a.(type) {
		case int64:
			return ds(e.a.(int64))
		case float64:
			return Fs(e.a.(float64))
		case rune:
			return d4s(e.a.(rune))
		case byte:
			return uus(e.a.(byte))
		case string:
			return string(e.a.(string))
		case []byte:
			return string(e.a.([]byte))
		default:
			E("type error")
			return ""
		}
	} else {
		return string(s(e.value))
	}
}
func (e *seOpFuncParam) Uch() rune {
	if e.a != nil {
		switch e.a.(type) {
		case int64:
			return rune(e.a.(int64))
		case float64:
			return rune(e.a.(float64))
		case rune:
			return rune(e.a.(rune))
		case byte:
			return rune(e.a.(byte))
		case string:
			return sd4(e.a.(string))
		case []byte:
			return zd4(e.a.([]byte))
		default:
			E("type error")
			return 0
		}
	} else {
		return sd4(string(s(e.value)))
	}
}
func (e *seOpFuncParam) Byte() byte {
	if e.a != nil {
		switch e.a.(type) {
		case int64:
			return byte(e.a.(int64))
		case float64:
			return byte(e.a.(float64))
		case rune:
			return byte(e.a.(rune))
		case byte:
			return byte(e.a.(byte))
		case string:
			return suu(e.a.(string))
		case []byte:
			return zuu(e.a.([]byte))
		default:
			E("type error")
			return 0
		}
	} else {
		return suu(string(s(e.value)))
	}
}

/*
定义表达式:

	3 + 3
	sin(23434)
	3+^343
	99!
	34*-343
	3**3
	aa:=22==44?66
	aa:=22==44 dkkdf? 66
	aa:={}=={} dkkdf? {}
	多个复合的函数单行表达式:
		a:=34-3*7/34-3
*/
type seOpFunc struct {
	LParamExpr      string
	LParam          se
	LParamInit      func() []*seOpFuncParam
	LParamAcceptm   map[string]bool
	Name            string
	RParamExpr      string
	RParam          se
	RParamInit      func() []*seOpFuncParam
	RParamAcceptm   map[string]bool
	ExecExpr        string
	Exec            se //一行或者多行可执行代码;
	ExecGoFunc      func(self, left, right se) (out se)
	ExecResult      se
	ExecResultExpr  string
	ExecResultTypem map[string]bool
	Priority        int
}

var seOpFuncsByPriority = [][]*seOpFunc{
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "**",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seFloat{value: fsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch any(l.Exec()).(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seMulMul).ExecResult = &seFloat{value: fsz(math.Pow(l.Exec().Float(), r.Exec().Float()))}
					//pq("any(sl).(*seMulMul).ExecResult", any(sl).(*seMulMul).ExecResult.Value())
					return any(sl).(*seMulMul).ExecResult
				default:
					E("type error for seMulMul")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "%",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seInt{value: dsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seRem).ExecResult = &seInt{value: dsz(l.Exec().Int() % r.Exec().Int())}
					//pq("any(sl).(*seRem).ExecResult", any(sl).(*seRem).ExecResult)
					return any(sl).(*seRem).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "*",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seFloat{value: fsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seMul).ExecResult = &seFloat{value: fsz(l.Exec().Float() * r.Exec().Float())}
					//pq("any(sl).(*seMul).ExecResult", any(sl).(*seMul).ExecResult, l.Exec().Float(), r.Exec().Float(), Fs(l.Exec().Float()*r.Exec().Float()))
					return any(sl).(*seMul).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "/",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seFloat{value: fsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seQuo).ExecResult = &seFloat{value: fsz(l.Exec().Float() / r.Exec().Float())}
					//pq("any(sl).(*seQuo).ExecResult", any(sl).(*seQuo).ExecResult, any(sl).(*seQuo).ExecResult.Float(), any(sl).(*seQuo).ExecResult.Value())
					return any(sl).(*seQuo).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "+",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seFloat{value: fsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seAdd).ExecResult = &seFloat{value: fsz(l.Exec().Float() + r.Exec().Float())}
					//pq("any(sl).(*seAdd).ExecResult", any(sl).(*seAdd).ExecResult)
					return any(sl).(*seAdd).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "-",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seFloat{value: fsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seSub).ExecResult = &seFloat{value: fsz(l.Exec().Float() - r.Exec().Float())}
					//pq("any(sl).(*seSub).ExecResult", any(sl).(*seSub).ExecResult)
					return any(sl).(*seSub).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "",
			Name:       "^",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seInt{value: dsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seXor).ExecResult = &seInt{value: dsz(^r.Exec().Int())}
					return any(sl).(*seXor).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "&",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seInt{value: dsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seAnd).ExecResult = &seFloat{value: dz(^r.Exec().Int())}
					return any(sl).(*seAnd).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "&^",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seInt{value: dsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seAndNot).ExecResult = &seInt{value: dsz(l.Exec().Int() &^ r.Exec().Int())}
					return any(sl).(*seAndNot).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "|",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seInt{value: dsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seOr).ExecResult = &seInt{value: dsz(l.Exec().Int() | r.Exec().Int())}
					return any(sl).(*seOr).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "<<",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seInt{value: dsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seShl).ExecResult = &seInt{value: dsz(l.Exec().Int() << r.Exec().Int())}
					return any(sl).(*seShl).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       ">>",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seInt{value: dsz(0)},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seShr).ExecResult = &seInt{value: dsz(l.Exec().Int() >> r.Exec().Int())}
					return any(sl).(*seShr).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seString|seRParen",
			Name:       "<",
			RParamExpr: "seInt|seFloat|seString|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seLess).ExecResult = &seBool{value: bsz(l.Exec().Float() < r.Exec().Float())}
					return any(sl).(*seLess).ExecResult
				case *seString:
					any(sl).(*seLess).ExecResult = &seBool{value: bsz(l.Exec().String() < r.Exec().String())}
					return any(sl).(*seLess).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       ">",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seGreater).ExecResult = &seBool{value: bsz(l.Exec().Float() > r.Exec().Float())}
					return any(sl).(*seGreater).ExecResult
				case *seString:
					any(sl).(*seGreater).ExecResult = &seBool{value: bsz(l.Exec().String() > r.Exec().String())}
					return any(sl).(*seGreater).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "<=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seLessEqual).ExecResult = &seBool{value: bsz(l.Exec().Float() <= r.Exec().Float())}
					return any(sl).(*seLessEqual).ExecResult
				case *seString:
					any(sl).(*seLessEqual).ExecResult = &seBool{value: bsz(l.Exec().String() <= r.Exec().String())}
					return any(sl).(*seLessEqual).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       ">=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seGreaterEqual).ExecResult = &seBool{value: bsz(l.Exec().Float() >= r.Exec().Float())}
					return any(sl).(*seGreaterEqual).ExecResult
				case *seString:
					any(sl).(*seGreaterEqual).ExecResult = &seBool{value: bsz(l.Exec().String() >= r.Exec().String())}
					return any(sl).(*seGreaterEqual).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "==",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seEqual).ExecResult = &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
					return any(sl).(*seEqual).ExecResult
				case *seString:
					any(sl).(*seOpFunc).ExecResult = &seString{value: bsz(l.Exec().String() == r.Exec().String())}
					return any(sl).(*seEqual).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seRParen",
			Name:       "!=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					any(sl).(*seNotEqual).ExecResult = &seBool{value: bsz(l.Exec().Int() != r.Exec().Int())}
					return any(sl).(*seNotEqual).ExecResult
				case *seString:
					any(sl).(*seNotEqual).ExecResult = &seBool{value: bsz(l.Exec().String() != r.Exec().String())}
					return any(sl).(*seNotEqual).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "",
			Name:       "!",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seBool:
					any(sl).(*seLNot).ExecResult = &seBool{value: bsz(!r.Exec().Bool())}
					return any(sl).(*seLNot).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seBool|seRParen",
			Name:       "&&",
			RParamExpr: "seInt|seFloat|seBool|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seBool:
					any(sl).(*seLAnd).ExecResult = &seBool{value: bsz(l.Exec().Bool() && r.Exec().Bool())}
					return any(sl).(*seLAnd).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seInt|seFloat|seBool|seRParen",
			Name:       "||",
			RParamExpr: "seInt|seFloat|seBool|seLParen",
			ExecResult: &seBool{value: z("false")},
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seBool:
					any(sl).(*seLOr).ExecResult = &seBool{value: bsz(l.Exec().Bool() || r.Exec().Bool())}
					return any(sl).(*seLOr).ExecResult
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       ":=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() != r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "+=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "-=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "*=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "/=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       ":=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "%=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "&=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "|=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "^=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "<<=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       ">>=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
		&seOpFunc{
			LParamExpr: "seIdent",
			Name:       "&^=",
			RParamExpr: "seInt|seFloat|seLParen",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				switch l.Exec().(type) {
				case *seInt, *seFloat, *seUchar, *seByte:
					return &seFloat{value: bsz(l.Exec().Int() == r.Exec().Int())}
				default:
					E("type error for seRem")
					return nil
				}
			},
		},
	},
	[]*seOpFunc{
		&seOpFunc{
			LParamExpr: "",
			Name:       "seInt",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seFloat",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seString",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seBytes",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seByte",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seUchar",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seTime",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seBool",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seLParen",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				pq("seLParen Exec r", r.Value())
				return r.Exec()
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seParenList",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seBrackList",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seBraceList",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seList",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				return sl
			},
		},
		&seOpFunc{
			LParamExpr: "",
			Name:       "seIdent",
			RParamExpr: "",
			ExecGoFunc: func(sl se, l se, r se) (o se) {
				if r.TypeName() == "seLParen" {
					var frl float64
					switch sl.Value() {
					case "abs":
						frl = math.Abs(r.Exec().Float())
					case "acos":
						frl = math.Acos(r.Exec().Float())
					case "acosh":
						frl = math.Acosh(r.Exec().Float())
					case "asin":
						frl = math.Asin(r.Exec().Float())
					case "asinh":
						frl = math.Asinh(r.Exec().Float())
					case "atan":
						frl = math.Atan(r.Exec().Float())
					// case "atan2":
					// 	frl = math.Atan2(r.Exec().Float())
					case "atanh":
						frl = math.Atanh(r.Exec().Float())
					case "cbrt":
						frl = math.Cbrt(r.Exec().Float())
					case "ceil":
						frl = math.Ceil(r.Exec().Float())
					// case "copysign":
					// 	frl = math.Copysign(r.Exec().Float())
					case "cos":
						frl = math.Cos(r.Exec().Float())
					case "cosh":
						frl = math.Cosh(r.Exec().Float())
					// case "dim":
					// 	frl = math.Dim(r.Exec().Float())
					case "erf":
						frl = math.Erf(r.Exec().Float())
					case "erfc":
						frl = math.Erfc(r.Exec().Float())
					case "exp":
						frl = math.Exp(r.Exec().Float())
					case "exp2":
						frl = math.Exp2(r.Exec().Float())
					case "expm1":
						frl = math.Expm1(r.Exec().Float())
					case "floor":
						frl = math.Floor(r.Exec().Float())
					case "gamma":
						frl = math.Gamma(r.Exec().Float())
					// case "hypot":
					// 	frl = math.Hypot(r.Exec().Float())
					case "ilogb":
						frl = float64(math.Ilogb(r.Exec().Float()))
					case "inf":
						frl = math.Inf(int(r.Exec().Int()))
					// case "is_inf":
					// 	b := math.IsInf(r.Exec().Float())
					// 	any(sl).(*seIdent).ExecResult = &seFloat{value: bsz(b)}
					// 	return any(sl).(*seIdent).ExecResult
					case "is_nan":
						b := math.IsNaN(r.Exec().Float())
						any(sl).(*seIdent).ExecResult = &seFloat{value: bsz(b)}
						return any(sl).(*seIdent).ExecResult
					case "j0":
						frl = math.J0(r.Exec().Float())
					case "j1":
						frl = math.J1(r.Exec().Float())
					// case "jn":
					// 	frl = math.Jn(r.Exec().Float())
					// case "ldexp":
					// 	frl = math.Ldexp(r.Exec().Float())
					case "log":
						frl = math.Log(r.Exec().Float())
					case "log10":
						frl = math.Log10(r.Exec().Float())
					case "log1p":
						frl = math.Log1p(r.Exec().Float())
					case "log2":
						frl = math.Log2(r.Exec().Float())
					case "logb":
						frl = math.Logb(r.Exec().Float())
					// case "max":
					// 	frl = math.Max(r.Exec().Float())
					// case "min":
					// 	frl = math.Min(r.Exec().Float())
					// case "mod":
					// 	frl = math.Mod(r.Exec().Float())
					// case "nan":
					// 	frl = math.NaN()
					// case "nextafter":
					// 	frl = math.Nextafter(r.Exec().Float())
					// case "pow":
					// 	frl = math.Pow(r.Exec().Float())
					// case "pow10":
					// 	frl = math.Pow10(r.Exec().Float())
					// case "remainder":
					// 	frl = math.Remainder(r.Exec().Float())
					// case "signbit":
					// 	frl = math.Signbit(r.Exec().Float())
					case "sin":
						frl = math.Sin(r.Exec().Float())
					case "sinh":
						frl = math.Sinh(r.Exec().Float())
					case "sqrt":
						frl = math.Sqrt(r.Exec().Float())
					case "tan":
						frl = math.Tan(r.Exec().Float())
					case "tanh":
						frl = math.Tanh(r.Exec().Float())
					case "trunc":
						frl = math.Trunc(r.Exec().Float())
					case "y0":
						frl = math.Y0(r.Exec().Float())
					case "y1":
						frl = math.Y1(r.Exec().Float())
					// case "yn":
					// 	frl = math.Yn(r.Exec().Float())
					default:
						E("Ident func error", sl.Value(), l, r)
					}
					any(sl).(*seIdent).ExecResult = &seFloat{value: fsz(frl)}
					//pq("any(sl).(*seSub).ExecResult", any(sl).(*seSub).ExecResult)
					return any(sl).(*seIdent).ExecResult
				}
				return sl.Parent().get(s(sl.String()))
			},
		},
	},
}

// 就是把seOpFuncsByPriority单列化的;
var seOpFuncsByPrioritym = make(map[string]*seOpFunc)

var name_se = make(map[string]se)

func seOpFuncToMap() {
	for pi, ops := range seOpFuncsByPriority {
		for _, op := range ops {
			lis := ssp(op.LParamExpr, "|")
			op.LParamAcceptm = make(map[string]bool)
			for _, li := range lis {
				op.LParamAcceptm[li] = true
			}
			lis = ssp(op.RParamExpr, "|")
			op.RParamAcceptm = make(map[string]bool)
			for _, li := range lis {
				op.RParamAcceptm[li] = true
			}
			op.Priority = len(seOpFuncsByPriority) - pi
			seOpFuncsByPrioritym[op.Name] = op
		}
	}
}

/*
规则:
同层次的解析为列表;
优先级高的要排列到前面;
类型没有优先级, 遇到类型加到左上角就行了, 或者等待解析下一个函数;
名称就是表示数据的词, 等待解析修饰, 或者等待解析函数;
修饰关系可能左修饰右,也可能是右修饰左, 修饰词是形容词, 应该像参数一样放在名字的左上角, 或者等待解析下一个函数;
修饰与被修饰词可以看着是一句行代码;
() 有序列表, 有数值索引, 条目可以有名字, 条目可以是任意行代码, 任意数据类型, 代表一个名字环境
[] 有序列表, 有数值索引, 条目可以有名字, 条目可以是任意行代码, 任意数据类型, 代表一个名字环境
{} 有序列表, 有数值索引, 条目可以有名字, 条目可以是任意行代码, 任意数据类型, 代表一个名字环境
解析后事件式执行
要一个筛选器:

	要一个链:
		构成树没有奇异, 且函数能完全包含;

解析后得到一个复合结构体, 运行后, 依据事件定义运行, 会有启动事件, 命令行, 或者图像界面, 或者图像输入, 声音输入等等, 依据这些的事件运行;
*/
func seOpFuncsGenerateGoParseFunc() (gofunccode string) {
	E("error")
	return gofunccode
}

// 扫描
func seScan(li []CodeChar, p int) (el se, np int) {
	for p < len(li) {
		switch li[p] {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			return sentenceToElesParseFloat(li, p)
		case '\'': //字符
			np, er := until(li, p, "'")
			if er != nil {
				return nil, 0
			}
			return &seUchar{value: li[p:np]}, np
		case '"':
			np, er := until(li, p, "\"")
			if er != nil {
				return nil, 0
			}
			return &seString{value: li[p:np]}, np
		case '+':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seAddAssign{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seAdd{value: li[p:np]}, np
			}
		case '-':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seSubAssign{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seSub{value: li[p:np]}, np
			}
		case '*':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seMulAssign{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '*' {
				np := p + 2
				return &seMulMul{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seMul{value: li[p:np]}, np
			}
		case '/':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seQuoAssign{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seQuo{value: li[p:np]}, np
			}
		case '%':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seRemAssign{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seRem{value: li[p:np]}, np
			}
		case '&':
			if p+2 < len(li) && li[p+1] == '^' && li[p+2] == '=' {
				np := p + 3
				return &seAndNotAssign{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '^' {
				np := p + 2
				return &seAndNot{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seAndAssign{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '&' {
				np := p + 2
				return &seLAnd{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seAnd{value: li[p:np]}, np
			}
		case '|':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seOrAssign{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '|' {
				np := p + 2
				return &seLOr{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seOr{value: li[p:np]}, np
			}
		case '^':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seXorAssign{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seXor{value: li[p:np]}, np
			}
		case '<':
			if p+2 < len(li) && li[p+1] == '<' && li[p+2] == '=' {
				np := p + 3
				return &seShlAssign{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '<' {
				np := p + 2
				return &seShl{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seLessEqual{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seLess{value: li[p:np]}, np
			}
		case '>':
			if p+2 < len(li) && li[p+1] == '>' && li[p+2] == '=' {
				np := p + 3
				return &seShrAssign{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '>' {
				np := p + 2
				return &seShr{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seGreaterEqual{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seGreater{value: li[p:np]}, np
			}
		case '=':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seEqual{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seAssign{value: li[p:np]}, np
			}
		case '!': //在bool左边是非运算; 在整数右边是阶乘运算;
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 1
				return &seNotEqual{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seLNot{value: li[p:np]}, np
			}
		case ':': //ident:expr; ident:inherit{}; aa{inherit,sdkdslf,dsaf,sdfds,adsfdf}
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seDefine{value: li[p:np]}, np
			} else { //list named item mark;
				E("pos", p, "baseExprParse sequence error:no seAssign")
			}
		case '.':
			np := p + 1
			return &seDot{value: li[p:np]}, np
		case '(':
			np := p + 1
			return &seLParen{value: li[p:np]}, np
		case '[':
			np := p + 1
			return &seLBrack{value: li[p:np]}, np
		case '{':
			np := p + 1
			return &seLBrace{value: li[p:np]}, np
		case ')':
			np := p + 1
			return &seRParen{value: li[p:np]}, np
		case ']':
			np := p + 1
			return &seRBrack{value: li[p:np]}, np
		case '}':
			np := p + 1
			return &seRBrace{value: li[p:np]}, np
		case ',':
			np := p + 1
			return &seComma{value: li[p:np]}, np
		case ';':
			np := p + 1
			return &seSemicolon{value: li[p:np]}, np
		case '?':
			np := p + 1
			return &seQuestion{value: li[p:np]}, np
		case ' ', '\t':
			np := p + 1
			isbls := false
			for li[np] == ' ' || li[np] == '\t' || li[np] == '\r' || li[np] == '\n' {
				if li[np] == '\r' || li[np] == '\n' {
					isbls = true
				}
				np += 1
			}
			if isbls {
				return &seNewlineSpace{value: li[p:np]}, np
			} else {
				return &seTabBlank{value: li[p:np]}, np
			}
		case '\r', '\n':
			np := p + 1
			for li[np] == ' ' || li[np] == '\t' || li[np] == '\r' || li[np] == '\n' {
				np += 1
			}
			return &seNewlineSpace{value: li[p:np]}, np
		default:
			uc, np := fu(li, p)
			if uc == '_' || identcharm[uc] {
				var identcs = []rune{uc}
				for np < len(li) {
					uc, np1 := fu(li, np)
					if uc >= '0' && uc <= '9' || uc == '_' || identcharm[uc] {
						identcs = append(identcs, uc)
						np = np1
					} else {
						break
					}
				}
				return &seIdent{value: li[p:np]}, np
			} else {
				E("unknow code char at", p, "identcharm[uc]", identcharm[uc], identcharm['s'], 's', s([]rune{50}), "uc, np", uc, np, s(li), li, "len(identcharm)", len(identcharm))
			}
		}
	}
	return nil, 0
}

func CanBeTopRight(cur, ce, cen se) (b bool) {
	if cur != nil {
		if cur.IsVerb() {
			if ce.IsVerb() == false {
				if cur.RightAccept(ce) {
					return true
				} else {
					pq("CanBeToRight", cur, ce, cen)
					return false
				}
			} else {
				if cen.IsVerb() {
					if cen.LeftAccept(ce) {
						if cen.Priority() > cur.Priority() {
							fo := seOpFuncsByPrioritym[cen.TypeName()]
							if cur.RightAccept(fo.ExecResult) {
								return true
							} else {
								E(cur, "right accept type error", ts(fo.ExecResult))
								return false
							}
						} else {
							pq("CanBeToRight")
							return false
						}
					} else {
						E(cen, "left accept type error", ts(ce))
						return false
					}
				} else {
					E(cur, ce, cen, "expr sequence error")
					return false
				}
			}
		} else {
			pq("CanBeToRight")
			return false
		}
	} else {
		pq("CanBeToRight")
		return false
	}
}

func CanBeBottomRight(cur, ce, cen se) (b se) {
	var cu se = cur
	for cu != nil {
		if cu.IsVerb() {
			if ce.LeftAccept(cu.ResultType()) {
				pq("ce.Priority() > cu.Priority()", ce.Priority(), cu.Priority(), "cu", cu, "ce", ce)
				if ce.Priority() > cu.Priority() {
					return cu.tRight()
				} else if ce.Priority() == cu.Priority() {
					return cu
				}
			}
		} else {
			if ce.LeftAccept(cu) {
				pq("cu.Parent()", cu.Parent(), cu.String(), cu.TypeName())
				if cu.Parent() != nil {
					pq(cu.Parent().Priority())
				}
				pq(ce.Priority())
				if cu.Parent() == nil || cu.Parent().Priority() < ce.Priority() || cu.Parent().TypeName() == "seLParen" {
					return cu
				}
			}
		}
		cu = cu.Parent()
	}
	return nil
}

func seParse(code []CodeChar) se {
	code = codeTrimSpace(code)
	//lis 通常只有一行, 为保持传统, 现在支持多行, 仅仅表示, 无名行代码列表;
	lis, _ := code2lines(code)
	var cur, ce se
	var p int
	var np int
	if len(lis) > 1 {
		cur = &seBraceList{}
	}
	for _, li := range lis {
		for ce, np = seScan(li, p); np != 0; ce, np = seScan(li, p) {
			if cur == nil {
				cur = ce
			} else {
				cen, _ := seScan(li, np)
				v1 := cur.IsVerb()
				v2 := ce.IsVerb()
				var v3 bool
				if cen != nil {
					v3 = cen.IsVerb()
				}
				var pt int
				var a se
				if ce.TypeName() == "seRParen" || ce.TypeName() == "seRBrack" || ce.TypeName() == "seRBrace" {
					for cu := cur.Parent(); cu != nil; cu = cu.Parent() {
						if cu.TypeName() == "seLParen" || cu.TypeName() == "seLBrack" || cu.TypeName() == "seLBrace" {
							if cu.Parent()!=nil && cu.Parent().TypeName()=="seIdent" {
								cur = cu.Parent()
								break
							}else{
								cur = cu
								break
							}
						}
					}
					p = np
					continue
				} else if v1 && v2 == false && v3 {
					if cur.RightAccept(ce) && cen.LeftAccept(ce) {
						pt = 1
					}
				} else if v1 == false && v2 && v3 == false {
					pt = 2
					var cu se = cur.Parent()
					for cu != nil {
						pq("cu", cu.Value(), cu.TypeName())
						if cu.IsVerb() {
							if ce.LeftAccept(cu.ResultType()) {
								if cu.Priority() > ce.Priority() {
									a = cu
								} else if cu.Priority() == ce.Priority() {
									a = cu
									break
								}
							}
						} else {
							break
						}
						cu = cu.Parent()
					}
					pq(2)
					if a == nil {
						a = cur
					}
				} else if v1 == false && v2 == false && v3 {
					//v1 should be seParenList seBrackList seBraceList
					pt = 1
				} else if v1 && v2 == false && v3 == false {
					//v3 should be seParenList seBrackList seBraceList
					pt = 1
				} else if v1 && v2 && v3 == false {
					if ce.IsLeftOpVerb() {
						pt = 1
					}
				} else if v1 == false && v2 && v3 {
					if ce.IsLeftOpVerb() {
						a = cur
						pq(2)
						pt = 2
					}
				} else if ce.TypeName() == "seLParen" || ce.TypeName() == "seLBrack" || ce.TypeName() == "seLBrace" {
					pt = 1
				} else if cur.TypeName() == "seLParen" && cen.TypeName() == "seRParen" {
					pt = 1
				}
				if a == nil {
					if cen != nil {
						pq("cur ce cen", s(li), cur.Value(), ce.Value(), cen.Value(), cur.TypeName(), ce.TypeName(), cen.TypeName(), cur.Value(), ce.Value(), cen.Value(), pt)
					} else {
						pq("cur ce cen", s(li), cur.Value(), ce.Value(), "", cur.TypeName(), ce.TypeName(), "", cur.Value(), ce.Value(), "", pt)
					}
				} else {
					if cen != nil {
						pq("cur ce cen", s(li), cur.Value(), ce.Value(), cen.Value(), "a", a.Value(), cur.TypeName(), ce.TypeName(), cen.TypeName(), cur.Value(), ce.Value(), cen.Value(), pt)
					} else {
						pq("cur ce cen", s(li), cur.Value(), ce.Value(), "", "a", a.Value(), cur.TypeName(), ce.TypeName(), "", cur.Value(), ce.Value(), "", pt)
					}
				}
				switch pt {
				case 1:
					cur.topright(ce)
					cur = ce
				case 2:
					a.bottomright(ce)
					cur = ce
				case 3:
					cur.root().PrintTree()
					for cu := cur.Parent(); cu != nil; cu = cu.Parent() {
						if cu.TypeName() == "seLParen" {
							cur = cu
							break
						}
					}
				default:
					pq("error", cur, ce, cen)
					cur.root().PrintTree()
					E(cur.TypeName(), ce.TypeName(), cen.TypeName())
				}
			}
			p = np
		}
	}
	if cur == nil {
		E("cur empty panic")
	}
	return cur.root()
}

//需要一个有时间,有空间,有关系链接, 食物时间线的一个数据库;
// var seOpPriority = [][]*seOpFunc{
// 	[]*seOpFunc{&seOpFunc{
// 		LParamInit:func()([]*seOpFuncParam){
// 			return []*seOpFuncParam{
// 				&seOpFuncParam{
// 					Name:"",
// 					Types:[]string{"seInt","seFloat"},
// 					Value:0,
// 				},
// 			},
// 		},
// 		Name:"seAdd",
// 		RParamInit:func()([]*seOpFuncParam){
// 			return []*seOpFuncParam{
// 				&seOpFuncParam{
// 					Name:"",
// 					Types:[]string{"seInt","seFloat"},
// 					Value:0,
// 				},
// 			},
// 		},
// 		Exec:func()(eo se){
// 			return
// 		},
// 	}
// }

var seBasePriority = [][]string{
	[]string{"**", "mulmul"},
	[]string{"%", "rem"},
	[]string{"*", "mul", "/", "quo"},
	[]string{"+", "add", "-", "sub"},
	[]string{"^", "xor"},
	[]string{"&", "and", "&^", "andxor"},
	[]string{"|", "or"},
	[]string{"<<", "shl", ">>", "shr"},
	[]string{"<", "less", ">", "greater", "<=", "lesseq", ">=", "greatereq"},
	[]string{"==", "equal", "!=", "notequal"},
	[]string{"!", "lonot"},
	[]string{"&&", "loand"},
	[]string{"||", "loor"},
	[]string{":=", "define", "=", "assign", "+=", "addassign", "-=", "subassign", "*=", "mulassign", "/=", "quoassign", "%=", "remassign", "&=", "andassign", "|=", "orassign", "^=", "xorassign", "<<=", "shlassign", ">>=", "shrassign", "&^=", "andxorassign"},
}

var seBasePrioritym = make(map[string]int)

var seBaseDef = [][]string{
	/*
				函数中支持基本的操作:
		 			:= 变量赋值定义
					sin(cos(3)) 基本函数
					**
					%
					*,/
					+,-
					^
					&,&^
					|
					<<,>>
					<,>,<=,>=
					==,!=
					!
					&&
					||
					:=,=,+=,-=,*=,/=,%=,&=,|=,^=,<<=,>>=,&^=
					return 返回
	*/
	[]string{"**", `(a seInt|seByte|seUChar|seFloat)**(b seInt|seByte|seUChar|seFloat){
		env.Set(a.String(),b)
	}
	`},
}

var seOpDef = [][]string{
	/*
		函数中支持基本的操作:
			:= 变量赋值定义
			sin(cos(3)) 基本函数
			**
			%
			*,/
			+,-
			^
			&,&^
			|
			<<,>>
			<,>,<=,>=
			==,!=
			!
			&&
			||
			:=,=,+=,-=,*=,/=,%=,&=,|=,^=,<<=,>>=,&^=
			return 返回
	*/

	[]string{"**", `(a seInt|seByte|seUChar|seFloat)**(b seInt|seByte|seUChar|seFloat){
		env.Set(a.String(),b)
	}
	`},
}

var seFollowCheck = [][]string{
	[]string{"西瓜", `(走动的)(any){
		if any.haveLeg==false {
			return false
	
	/*
	函数中支持基本的操作:
		:= 变量赋值定义
		sin(cos(3)) 基本函数
		
		return 返回
	*/		}
	}`,
	},
	[]string{"西瓜", `(圆的的)西瓜(在|是){
		
	}
	`},
}

var identcharm = make(map[rune]bool)

func init() {
	for i, n := range sePriority {
		for _, m := range n {
			sePrioritym[m] = i
		}
	}
	for i, n := range seBasePriority {
		for _, m := range n {
			seBasePrioritym[m] = i
		}
	}
	ucs := []rune(cnchars)
	for a := 'a'; a < 'z'; a += 1 {
		identcharm[a] = true
	}
	for a := 'A'; a < 'Z'; a += 1 {
		identcharm[a] = true
	}
	for _, a := range ucs {
		identcharm[a] = true
	}
	seOpFuncToMap()
}

type SeID uint64

const (
	SeInt          SeID = 0b1
	SeFloat             = 0b10
	SeString            = 0b100  //range get UChar
	SeBytes             = 0b1000 //range get Char
	SeByte              = 0b10000
	SeUchar             = 0b100000
	SeTime              = 0b1000000 //nano second count | year time
	SeBool              = 0b10000000
	SeIdent             = 0b100000000
	SeEllipsis          = 0b1000000000
	SeMulMul            = 0b10000000000
	SeRem               = 0b100000000000
	SeMul               = 0b1000000000000
	SeQuo               = 0b10000000000000
	SeAdd               = 0b100000000000000
	SeSub               = 0b1000000000000000
	SeAnd               = 0b10000000000000000
	SeOr                = 0b100000000000000000
	SeXor               = 0b1000000000000000000
	SeShl               = 0b10000000000000000000
	SeShr               = 0b100000000000000000000
	SeAndNot            = 0b1000000000000000000000
	SeLess              = 0b10000000000000000000000
	SeLessEq            = 0b100000000000000000000000
	SeGreater           = 0b1000000000000000000000000
	SeGreaterEq         = 0b10000000000000000000000000
	SeLAnd              = 0b100000000000000000000000000
	SeLOr               = 0b1000000000000000000000000000
	SeLNot              = 0b10000000000000000000000000000
	SeEqual             = 0b100000000000000000000000000000
	SeNotEqual          = 0b1000000000000000000000000000000
	SeAddAssign         = 0b10000000000000000000000000000000
	SeSubAssign         = 0b100000000000000000000000000000000
	SeMulAssign         = 0b1000000000000000000000000000000000
	SeQuoAssign         = 0b10000000000000000000000000000000000
	SeRemAssign         = 0b100000000000000000000000000000000000
	SeAndAssign         = 0b1000000000000000000000000000000000000
	SeOrAssign          = 0b10000000000000000000000000000000000000
	SeXorAssign         = 0b100000000000000000000000000000000000000
	SeShlAssign         = 0b1000000000000000000000000000000000000000
	SeShrAssign         = 0b10000000000000000000000000000000000000000
	SeAndNotAssign      = 0b100000000000000000000000000000000000000000
	SeDefine            = 0b1000000000000000000000000000000000000000000
	SeAssign            = 0b10000000000000000000000000000000000000000000
	SeLParen            = 0b100000000000000000000000000000000000000000000
	SeRParen            = 0b1000000000000000000000000000000000000000000000
	SeLBrack            = 0b10000000000000000000000000000000000000000000000
	SeRBrack            = 0b100000000000000000000000000000000000000000000000
	SeLBrace            = 0b1000000000000000000000000000000000000000000000000
	SeRBrace            = 0b10000000000000000000000000000000000000000000000000
	SeComma             = 0b100000000000000000000000000000000000000000000000000
	SePeriod            = 0b1000000000000000000000000000000000000000000000000000
	SeSemicolon         = 0b10000000000000000000000000000000000000000000000000000
	SeColon             = 0b100000000000000000000000000000000000000000000000000000
	SeQuestion          = 0b1000000000000000000000000000000000000000000000000000000
	SeBlank             = 0b10000000000000000000000000000000000000000000000000000000
	SeNewline           = 0b100000000000000000000000000000000000000000000000000000000
	SeTab               = 0b1000000000000000000000000000000000000000000000000000000000
	SeSpace             = 0b10000000000000000000000000000000000000000000000000000000000
	SeParenList         = 0b100000000000000000000000000000000000000000000000000000000000
	SeBrackList         = 0b1000000000000000000000000000000000000000000000000000000000000
	SeBraceList         = 0b10000000000000000000000000000000000000000000000000000000000000
	SeList              = 0b100000000000000000000000000000000000000000000000000000000000000
)

var seVerbs = make(map[string]bool)
var buildinfuncs = map[string]func(p se, l se, r se) (o se){
	"seInt": func(p se, l se, r se) (o se) {
		return p
	},
	"seFloat": func(p se, l se, r se) (o se) {
		return p
	},
	"seString": func(p se, l se, r se) (o se) {
		return p
	},
	"seUchar": func(p se, l se, r se) (o se) {
		return p
	},
	"seByte": func(p se, l se, r se) (o se) {
		return p
	},
	"seAdd": func(p se, l se, r se) (o se) {
		switch l.Exec().(type) {
		case *seInt, *seFloat, *seUchar, *seByte:
			return &seFloat{value: fsz(l.Exec().Float() + r.Exec().Float())}
		case *seString:
			return &seFloat{value: []byte(l.Exec().Str() + r.Exec().Str())}
		default:
			E("type error for seAdd")
			return nil
		}
	},
	"seMul": func(p se, l se, r se) (o se) {
		switch l.Exec().(type) {
		case *seInt, *seFloat, *seUchar, *seByte:
			return &seFloat{value: fsz(l.Exec().Float() * r.Exec().Float())}
		default:
			E("type error for seAdd")
			return nil
		}
	},
}

type se interface {
	String() string
	TypeName() string
	topleft(ei se)
	topright(ei se)
	bottomleft(ei se)
	bottomright(ei se)
	tleft(ei se)
	tright(ei se)
	bleft(ei se)
	bright(ei se)
	RParamAccept(se) bool
	PrintTree(deep ...int)
	root() se
	Exec() se
	Int() int64
	Float() float64
	Bool() bool
	Str() string
	Uch() rune
	Byte() byte
	IsLeftOpVerb() bool
	IsRightOpVerb() bool
	LeftAccept(se) bool
	RightAccept(se) bool
	IsVerb() bool
	ResultType() se
	Priority() int
	Parent() se
	tLeft() (ei se)
	tRight() (ei se)
	bLeft() (ei se)
	bRight() (ei se)
	get(name string) se
	set(name string, v se) bool
	Value() string
}

// type seVerb struct {
// 	name        string
// 	left        Def
// 	right       Def
// 	verb        string
// 	fu          func(...any) any
// 	left_value  Def
// 	right_value Def
// 	value       any
// 	ele         []Ogse
// }

//var VerbPriority = []string{}

func sentenceToElesParseSpace(li []CodeChar, p int) (se se, np int) {
	for np = p; np < len(li); {
		if li[np] == ' ' || li[np] == '\t' || li[np] == '\r' || li[np] == '\n' {
			np += 1
		} else {
			break
		}
	}
	return &seSpace{value: li[p:np]}, np
}

func sentenceToElesParseFloat(li []CodeChar, p int) (se se, np int) {
	bdot := false
	for np = p; np < len(li); {
		if li[np] >= '0' && li[np] <= '9' {
			np += 1
		} else if bdot == false && li[np] == '.' {
			bdot = true
			np += 1
		} else {
			break
		}
	}
	if bdot == false {
		return &seInt{value: li[p:np]}, np
	} else {
		return &seFloat{value: li[p:np]}, np
	}
}

// func sesToTree(phs [][]CodeChar) (wt se) {
// 	//所有列表变为一个占位元素
// 	var ses []se
// 	for p:=0;p<len(phs);p+=1 {
// 		switch s(ph) {
// 		case "(":
// 			np,er:=senEleUntil(phs,p,")")
// 			phs[p]=phs[np]
// 			phs=append(phs,phs[np:]...)
// 		case "[":
// 			nele, np:=senEleUntil(phs,p,"]")
// 			phs[p]=nele
// 			phs=append(phs,phs[np:]...)
// 		case "{":
// 			nele, np:=senEleUntil(phs,p,"}")
// 			phs[p]=nele
// 			phs=append(phs,phs[np:]...)
// 		default:
// 			ses=append(ses, &sesymbol{value:phs[p]})
// 	        p+=1
// 		}
// 	}
// 	//找出所有动词
// 	return senEleToVerbTree(phs)
// }

// var seVerb = []Priority{
// 	&Priority{"!","Int",""},
// 	&Priority{"+","Int","Float"},
// }

// func sesVerbToTree(phs []se) (wt se) {
// 	for _,ph:=range phs {
// 		switch sph:=s(ph) {
// 		case  "(":
// 			eles
// 			ele,np:=treenise(phs,p)

// 		case "[":
// 		case "{":
// 		case "-":
// 			switch cur.lit {
// 			case "*":

// 			}
// 		case "+":
// 			switch preverb {
// 			case "*":
// 				addv:=newaddv()
// 				addv.topleft=cur
// 				addv.topright=val
// 				cur=addv
// 			case ")":
// 			}
// 			verb.Priority
// 		case "*":
// 			switch preverb {
// 			case "+":
// 				mulv:=newmulv()
// 				mulv.bmleft(cur)
// 				mulv.topright(val)
// 				cur=mulv
// 			case "*":
// 				mulv:=newmulv()
// 				mulv.topleft(cur)
// 				mulv.topright(val)
// 				cur=mulv
// 			}
// 			verb.Priority

// 		case *ParenList:
// 			nls:=sesVerbToTree(ph.eles)
// 			switch nls.(type) {
// 			case *seVerb:
// 				ph.eles=[]se{nls}
// 			case *seList:
// 				ph.eles=nls.eles
// 			}
// 		case *BrackList:
// 			nls:=sesVerbToTree(ph.eles)
// 			switch nls.(type) {
// 			case *seVerb:
// 				ph.eles=[]se{nls}
// 			case *seList:
// 				ph.eles=nls.eles
// 			}
// 		case *BraceList:
// 			nls:=sesVerbToTree(ph.eles)
// 			switch nls.(type) {
// 			case *seVerb:
// 				ph.eles=[]se{nls}
// 			case *seList:
// 				ph.eles=nls.eles
// 			}
// 		}
// 	}
// 	//找到所有动词

// 	allverbs:=[]string{}
// 	allverbsprotiry:=[]int{}
// 	for _,ph:=range phs {
// 		switch ph.(type) {
// 		case *seIdent:
// 			verbm[ph.String()]
// 		}
// 	}

// 	//排序动词按优先级
// 	sort verb
// 	//用排序后动词构建句子词树
// 	for _,ph:=range phs {
// 		switch sph:=ph.(type) {
// 		case *Verb:
// 			switch sph.OpType {
// 			case LeftOp:
// 				v:=&Verb{Left:phs[:p],name:"")
// 				phs=append(phs[:p-1],v,phs[p+1:])
// 			case RightOp:
// 				v:=&Verb{Left:phs[:p],name:"")
// 				phs=append(phs[:p-1],v,phs[p+1:])
// 			case LeftRightOp:
// 				v:=&Verb{Left:phs[:p],name:"")
// 				phs=append(phs[:p-1],v,phs[p+1:])
// 			}
// 			nele, np:=wordUntil(phs,p,")")
// 			phs[i]=nele
// 		case *ParenList:
// 			senEleToVerbTree(sph.eles)

// 		}
// 	}

// 	//递归运行
// 	for _,ph:=range phs {
// 		switch sph:=ph.(type) {
// 		case *Verb:
// 			switch sph.OpType {
// 			case LeftOp:
// 				v:=&Verb{Left:phs[:p],name:"")
// 				phs=append(phs[:p-1],v,phs[p+1:])
// 			case RightOp:
// 				v:=&Verb{Left:phs[:p],name:"")
// 				phs=append(phs[:p-1],v,phs[p+1:])
// 			case LeftRightOp:
// 				v:=&Verb{Left:phs[:p],name:"")
// 				phs=append(phs[:p-1],v,phs[p+1:])
// 			}
// 			nele, np:=wordUntil(phs,p,")")
// 			phs[i]=nele
// 		case *ParenList:
// 			senEleToVerbTree(sph.eles)

// 		}
// 	}

// 	if len(phs)>1 {
// 		return &seList{value:phs}
// 	}else if len(phs)==1  {
// 		return phs[0]
// 	}else{
// 		return nil
// 	}
// }

// func senEleUntil(eles *[]se, p int, et string) (np int, err error) {
// 	for p < len(src) {
// 		switch src[p] {
// 		case '{':
// 			if !(et == "\"") {
// 				p, err = senEleUntil(src, p+1, "}")
// 				*eles[p]=&seBraceList{value:*eles[p:np]}
// 				*eles=append(*eles,eles[np:]...)
// 			}else{
// 				p+=1
// 			}
// 		case '[':
// 			if !(et == "\"") {
// 				p, err = senEleUntil(src, p+1, "]")
// 				*eles[p]=&seBraceList{value:*eles[p:np]}
// 				*eles=append(*eles,eles[np:]...)
// 			}else{
// 				p+=1
// 			}
// 		case '(':
// 			if !(et == "\"") {
// 				p, err = senEleUntil(src, p+1, ")")
// 				*eles[p]=&seBraceList{value:*eles[p:np]}
// 				*eles=append(*eles,eles[np:]...)
// 			}else{
// 				p+=1
// 			}
// 		default:
// 			p += 1
// 		}
// 		if e != nil {
// 			return p, err
// 		}
// 		if bytes.HasPrefix(src[p:], z(et)) {
// 			return p + len(et), nil
// 		}
// 	}
// 	return np, err
// }

// func sentenceToEles(li []CodeChar) (phs []se) {
// 	for p:=0;p<len(li); {
// 		switch li[p] {
// 		case ' ','\t','\r','\n':
// 			_,p=sentenceToElesParseSpace(li,p)
// 		case '0','1','2','3','4','5','6','7','8','9':
// 			ft,p=sentenceToElesParseFloat(li,p)
// 			phs=append(phs,ft)
// 		case '+','-','*','/','%','^':
// 			if p+1<len(li) && li[p+1]=='=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 				p+=2
// 			}else{
// 				phs=append(phs,&sesymbol{value:li[p:p+1]})
// 				p+=1
// 			}
// 		case '|':
// 			if p+1<len(li) && li[p+1]=='=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 				p+=2
// 			}else if p+1<len(li) && li[p+1]=='|' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 				p+=2
// 			}else{
// 				phs=append(phs,&sesymbol{value:li[p:p+1]})
// 				p+=1
// 			}
// 		case '&':
// 			if p+1<len(li) && li[p+1]=='=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 				p+=2
// 			}else if p+1<len(li) && li[p+1]=='&' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 				p+=2
// 			}else if p+1<len(li) && li[p+1]=='^' && li[p+2]=='=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+3]})
// 				p+=2
// 			}else if p+1<len(li) && li[p+1]=='^' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 				p+=2
// 			}else{
// 				phs=append(phs,&sesymbol{value:li[p:p+1]})
// 				p+=1
// 			}
// 		case '(',')','[', ']','{','}':
// 			phs=append(phs,&sesymbol{value:li[p:p+1]})
// 			p+=1
// 		case '<':
// 			if p+1<len(li) && li[p+1]=='=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 				p+=1
// 			}else if p+1<len(li) && li[p+1]=='<' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 			}else{
// 				phs=append(phs,&sesymbol{value:li[p:p+1]})
// 			}
// 		case '>':
// 			if p+1<len(li) && li[p+1]=='=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 			}else if p+1<len(li) && li[p+1]=='>' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 			}else{
// 				phs=append(phs,&sesymbol{value:li[p:p+1]})
// 			}
// 		case '=':
// 			if p+1<len(li) && li[p+1]=='=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 			}else{
// 				phs=append(phs,&sesymbol{value:li[p:p+1]})
// 			}
// 		case '"':
// 			p+=1
// 			ses,np:=until(li,p,"\"")
// 			phs=append(phs,ses)
// 			p=np
// 		case '!':
// 			if src[p+1] == '=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 			} else {
// 			=append(phs,&sesymbol{value:li[p:p+1]})
// 			}
// 		case ':':
// 			if src[p+1] == '=' {
// 				phs=append(phs,&sesymbol{value:li[p:p+2]})
// 			} else {
// 				phs=append(phs,&sesymbol{value:li[p:p+1]})
// 			}
// 		case '.':
// 			if p+2<len(li) && li[p+1] == '.' && li[p+2] == '.' {
// 				phs=append(phs,&sesymbol{value:li[p:p+3]})
// 			} else {
// 				phs=append(phs,&sesymbol{value:li[p:p+1]})
// 			}
// 		case ',':
// 			phs=append(phs,&sesymbol{value:li[p:p+1]})
// 		case ';':
// 			phs=append(phs,&sesymbol{value:li[p:p+1]})
// 		//case '?':
// 		//case '#':
// 		//case '@':
// 		//case '$':
// 		//case '~':
// 		//case '_':
// 		//case '`':
// 		default:

// 		}
// 	}
// 	return phs
// }

// func sentenceScan(li []CodeChar,defs []*Def) (se se, er error) {
// 	var p int
// 	for {
// 		switch c:=li[p] {

// 		}
// 	}
// }

// 没能解析返回0
func baseScan(li []CodeChar, p int) (el se, np int) {
	for p < len(li) {
		switch li[p] {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			return sentenceToElesParseFloat(li, p)
		case '\'': //字符
			np, er := until(li, p, "'")
			if er != nil {
				return nil, 0
			}
			return &seUchar{value: li[p:np]}, np
		case '"':
			np, er := until(li, p, "\"")
			if er != nil {
				return nil, 0
			}
			return &seString{value: li[p:np]}, np
		case '+':
			np := p + 1
			return &seAdd{value: li[p:np]}, np
			//=
		case '-':
			np := p + 1
			return &seSub{value: li[p:np]}, np
			//=
		case '*':
			if p+1 < len(li) && li[p+1] == '*' {
				np := p + 2
				return &seMulMul{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seMul{value: li[p:np]}, np
			}
			//=
		case '/':
			np := p + 1
			return &seQuo{value: li[p:np]}, np
			//=
		case '%':
			np := p + 1
			return &seRem{value: li[p:np]}, np
			//=
		case '&':
			if p+1 < len(li) && li[p+1] == '^' {
				np := p + 2
				return &seAndNot{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '&' {
				np := p + 2
				return &seLAnd{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seAnd{value: li[p:np]}, np
			}
			//^=
			//=
		case '|':
			if p+1 < len(li) && li[p+1] == '|' {
				np := p + 2
				return &seLOr{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seOr{value: li[p:np]}, np
			}
			//=
		case '^':
			np := p + 1
			return &seXor{value: li[p:np]}, np
			//=",
		case '<':
			if p+1 < len(li) && li[p+1] == '<' {
				np := p + 2
				return &seXor{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seLessEqual{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seLess{value: li[p:np]}, np
			}
			//<=
		case '>':
			if p+1 < len(li) && li[p+1] == '<' {
				np := p + 2
				return &seShr{value: li[p:np]}, np
			} else if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seGreaterEqual{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seGreater{value: li[p:np]}, np
			}
			//>=
		case '=':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seEqual{value: li[p:np]}, np
			} else {
				E("pos", p, "baseExprParse sequence error:= assign not allowed")
			}
		case '!':
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 1
				return &seNotEqual{value: li[p:np]}, np
			} else {
				np := p + 1
				return &seLNot{value: li[p:np]}, np
			}
			//=",
		case ':': //ident:expr; ident:inherit{}; aa{inherit,sdkdslf,dsaf,sdfds,adsfdf}
			if p+1 < len(li) && li[p+1] == '=' {
				np := p + 2
				return &seDefine{value: li[p:np]}, np
			} else {
				E("pos", p, "baseExprParse sequence error:no seAssign")
			}
			//=",
		case '.':
			E("pos", p, "baseExprParse sequence error:no seDot")
			//...",
		case '(':
			np := p + 1
			return &seLParen{value: li[p:np]}, np
		case '[':
			E("pos", p, "baseExprParse sequence error:no seLBrack")
		case '{':
			E("pos", p, "baseExprParse sequence error:no seLBrace")
		case ')':
			np := p + 1
			return &seRParen{value: li[p:np]}, np
		case ']':
			E("pos", p, "baseExprParse sequence error:no seRBrack")
		case '}':
			E("pos", p, "baseExprParse sequence error:no seRBrace")
		case ',':
			E("pos", p, "baseExprParse sequence error:no seComma")
		case ';':
			E("pos", p, "baseExprParse sequence error:no seSemicolon")
		case '?':
			E("pos", p, "baseExprParse sequence error:no seQuestion")
		case ' ', '\t':
			np := p + 1
			isbls := false
			for li[np] == ' ' || li[np] == '\t' || li[np] == '\r' || li[np] == '\n' {
				if li[np] == '\r' || li[np] == '\n' {
					isbls = true
				}
				np += 1
			}
			if isbls {
				return &seNewlineSpace{value: li[p:np]}, np
			} else {
				return &seTabBlank{value: li[p:np]}, np
			}
		case '\r', '\n':
			np := p + 1
			for li[np] == ' ' || li[np] == '\t' || li[np] == '\r' || li[np] == '\n' {
				np += 1
			}
			return &seNewlineSpace{value: li[p:np]}, np
		default:
			uc, np := fu(li, p)
			if uc == '_' || identcharm[uc] {
				var identcs = []rune{uc}
				for np < len(li) {
					uc, np = fu(li, p)
					if uc >= '0' && uc <= '9' || uc == '_' || identcharm[uc] {
						identcs = append(identcs, uc)
					} else {
						break
					}
				}
				return &seIdent{value: li[p:np]}, np
			} else {
				E("unknow code char at", p, li)
			}
		}
	}
	return nil, 0
}

// (jdskfjd|dslkjf|djslkfjdskl|) aaaa
// 	sdfdsf ( dslfjldsaf,dsfjsdklafjldsf,sd,fdsafsdf,sdfsdafdsaf,sdfsdafdsf) => {}
// 	dsafds ( dslfjldsaf,dsfjsdklafjldsf,sd,fdsafsdf,sdfsdafdsaf,sdfsdafdsf) => {}
// 	dsafdsf ( dslfjldsaf,dsfjsdklafjldsf,sd,fdsafsdf,sdfsdafdsaf,sdfsdafdsf) => {}

// (sdskjaflkds|sdlfkjsdlf|dslkjafdls) % (sdfdsafd|sfldjsfl|dsfjdklsjf)
// (sdkljfklds|jsdlkfjsdlf|jdslkfjlsdf|jdslkfjsdlf|dslkfjdslf) % (sdlfjdslf|jsdklfjsdlaf|sdlafldfld|dslafjldsajfld)

//一个解析是包或者多句: 句是行是函数定义构成, 行有执行函数,执行函数执行就基础表达式构成.
//函数最多只有左参数右参数输出;
/*
探索由函数优先级定义表生成解析函数可能性:
	1. 一行有一个或者多个函数连接而成
	2. 解析开始,解析到只有右参数函数或者类型,
		2.2 只有右参数函数, 解析参数
		2.2 类型, 下一步解析可能的函数
*/
//能计算为单个值的表达式解析,如: 3-3/3, sin(3+34), "jsdlkf"+"ldskjfkld", dsf+"lksfjd", [3,343], {434,32434},(3434,23434),[dsf:34,sdf:4545],{sdf:345,dsf:944},(sdf:994,llldd:992);
func baseValueExprParse(li []CodeChar, p int) (el se, er error) {
	var cur se
	for li[p] == ' ' || li[p] == '\t' || li[p] == '\r' || li[p] == '\n' {
		p += 1
	}
	for p < len(li) {
		switch li[p] {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			ce, np := sentenceToElesParseFloat(li, p)
			p = np
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					E("pos", p, "baseExprParse sequence error:seInt,seFloat")
				case *seFloat:
					E("pos", p, "baseExprParse sequence error:seFloat,seFloat")
				case *seString:
					E("pos", p, "baseExprParse sequence error:seString,seFloat")
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes,seFloat")
				case *seByte:
					E("pos", p, "baseExprParse sequence error:seByte,seFloat")
				case *seUchar:
					E("pos", p, "baseExprParse sequence error:seUchar,seFloat")
				case *seTime:
					E("pos", p, "baseExprParse sequence error:seTime,seFloat")
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool,seFloat")
				case *seIdent:
					E("pos", p, "baseExprParse sequence error:seIdent,seFloat")
				case *seAdd:
					pq(cur, ce)
					cur.topright(ce)
					pq(cur, ce)
					cur = ce
				case *seSub:
					cur.topright(ce)
					cur = ce
				case *seMul:
					cur.topright(ce)
					cur = ce
				case *seQuo:
					cur.topright(ce)
					cur = ce
				case *seRem:
					cur.topright(ce)
					cur = ce
				case *seAnd:
					cur.topright(ce)
					cur = ce
				case *seOr:
					cur.topright(ce)
					cur = ce
				case *seXor:
					cur.topright(ce)
					cur = ce
				case *seShl:
					cur.topright(ce)
					cur = ce
				case *seShr:
					cur.topright(ce)
					cur = ce
				case *seAndNot:
					cur.topright(ce)
					cur = ce
				case *seLAnd:
					cur.topright(ce)
					cur = ce
				case *seLOr:
					cur.topright(ce)
					cur = ce
				case *seLNot:
					cur.topright(ce)
					cur = ce
				case *seEqual:
					cur.topright(ce)
					cur = ce
				case *seLess:
					cur.topright(ce)
					cur = ce
				case *seLessEqual:
					cur.topright(ce)
					cur = ce
				case *seGreater:
					cur.topright(ce)
					cur = ce
				case *seGreaterEqual:
					cur.topright(ce)
					cur = ce
				case *seNotEqual:
					cur.topright(ce)
					cur = ce
				case *seLParen:
					//any(cur).(*seImpl).bottomLeft.topright(&seParenList{es: []se{ce}})
					cur = ce
				case *seLBrack:
					//any(cur).(*seImpl).bottomLeft.topright(&seBrackList{es: []se{ce}})
					cur = ce
				case *seLBrace:
					//any(cur).(*seImpl).bottomLeft.topright(&seBraceList{es: []se{ce}})
					cur = ce
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen,seFloat")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack,seFloat")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace,seFloat")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList,seFloat")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList,seFloat")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList,seFloat")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine,seFloat")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign,seFloat")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign,seFloat")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign,seFloat")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign,seFloat")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign,seFloat")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign,seFloat")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign,seFloat")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign,seFloat")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign,seFloat")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign,seFloat")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign,seFloat")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign,seFloat")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
		case '\'': //字符
			np, er := until(li, p, "'")
			if er != nil {
				return nil, e(er)
			}
			ce := &seUchar{value: li[p:np]}
			p = np
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					E("pos", p, "baseExprParse sequence error:seInt,seUchar")
				case *seFloat:
					E("pos", p, "baseExprParse sequence error:seUchar,seUchar")
				case *seString:
					E("pos", p, "baseExprParse sequence error:seString,seUchar")
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes,seUchar")
				case *seByte:
					E("pos", p, "baseExprParse sequence error:seByte,seUchar")
				case *seUchar:
					E("pos", p, "baseExprParse sequence error:seUchar,seUchar")
				case *seTime:
					E("pos", p, "baseExprParse sequence error:seTime,seUchar")
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool,seUchar")
				case *seIdent:
					E("pos", p, "baseExprParse sequence error:seIdent,seUchar")
				case *seAdd:
					cur.topright(ce)
					cur = ce
				case *seSub:
					cur.topright(ce)
					cur = ce
				case *seMul:
					cur.topright(ce)
					cur = ce
				case *seQuo:
					cur.topright(ce)
					cur = ce
				case *seRem:
					cur.topright(ce)
					cur = ce
				case *seAnd:
					cur.topright(ce)
					cur = ce
				case *seOr:
					cur.topright(ce)
					cur = ce
				case *seXor:
					cur.topright(ce)
					cur = ce
				case *seShl:
					cur.topright(ce)
					cur = ce
				case *seShr:
					cur.topright(ce)
					cur = ce
				case *seAndNot:
					cur.topright(ce)
					cur = ce
				case *seLAnd:
					cur.topright(ce)
					cur = ce
				case *seLOr:
					cur.topright(ce)
					cur = ce
				case *seLNot:
					cur.topright(ce)
					cur = ce
				case *seEqual:
					cur.topright(ce)
					cur = ce
				case *seLess:
					cur.topright(ce)
					cur = ce
				case *seLessEqual:
					cur.topright(ce)
					cur = ce
				case *seGreater:
					cur.topright(ce)
					cur = ce
				case *seGreaterEqual:
					cur.topright(ce)
					cur = ce
				case *seNotEqual:
					cur.topright(ce)
					cur = ce
				case *seLParen:
					//any(cur).(*seImpl).bottomLeft.topright(&seParenList{es: []se{ce}})
					cur = ce
				case *seLBrack:
					//any(cur).(*seImpl).bottomLeft.topright(&seBrackList{es: []se{ce}})
					cur = ce
				case *seLBrace:
					//any(cur).(*seImpl).bottomLeft.topright(&seBraceList{es: []se{ce}})
					cur = ce
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen,seUchar")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack,seUchar")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace,seUchar")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList,seUchar")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList,seUchar")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList,seUchar")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine,seUchar")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign,seUchar")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign,seUchar")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign,seUchar")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign,seUchar")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign,seUchar")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign,seUchar")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign,seUchar")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign,seUchar")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign,seUchar")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign,seUchar")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign,seUchar")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign,seUchar")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
		case '"':
			np, er := until(li, p, "\"")
			if er != nil {
				return nil, e(er)
			}
			ce := &seString{value: li[p:np]}
			p = np
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					E("pos", p, "baseExprParse sequence error:seInt,seString")
				case *seFloat:
					E("pos", p, "baseExprParse sequence error:seFloat,seString")
				case *seString:
					E("pos", p, "baseExprParse sequence error:seString,seString")
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes,seString")
				case *seByte:
					E("pos", p, "baseExprParse sequence error:seByte,seString")
				case *seUchar:
					E("pos", p, "baseExprParse sequence error:seUchar,seString")
				case *seTime:
					E("pos", p, "baseExprParse sequence error:seTime,seString")
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool,seString")
				case *seIdent:
					E("pos", p, "baseExprParse sequence error:seIdent,seString")
				case *seAdd:
					cur.topright(ce)
					cur = ce
				case *seSub:
					E("pos", p, "baseExprParse sequence error:seSub,seString")
				case *seMul:
					E("pos", p, "baseExprParse sequence error:seMul,seString")
				case *seQuo:
					E("pos", p, "baseExprParse sequence error:seQuo,seString")
				case *seRem:
					E("pos", p, "baseExprParse sequence error:seRem,seString")
				case *seAnd:
					E("pos", p, "baseExprParse sequence error:seAnd,seString")
				case *seOr:
					E("pos", p, "baseExprParse sequence error:seOr,seString")
				case *seXor:
					E("pos", p, "baseExprParse sequence error:seXor,seString")
				case *seShl:
					E("pos", p, "baseExprParse sequence error:seShl,seString")
				case *seShr:
					E("pos", p, "baseExprParse sequence error:seShr,seString")
				case *seAndNot:
					E("pos", p, "baseExprParse sequence error:seAndNot,seString")
				case *seLAnd:
					E("pos", p, "baseExprParse sequence error:seLoand,seString")
				case *seLOr:
					E("pos", p, "baseExprParse sequence error:seLoor,seString")
				case *seLNot:
					E("pos", p, "baseExprParse sequence error:seLonot,seString")
				case *seEqual:
					E("pos", p, "baseExprParse sequence error:seEqual,seString")
				case *seLess:
					E("pos", p, "baseExprParse sequence error:seLess,seString")
				case *seLessEqual:
					E("pos", p, "baseExprParse sequence error:seLessEqual,seString")
				case *seGreater:
					E("pos", p, "baseExprParse sequence error:seGreater,seString")
				case *seGreaterEqual:
					E("pos", p, "baseExprParse sequence error:seGreaterEqual,seString")
				case *seNotEqual:
					E("pos", p, "baseExprParse sequence error:seNotEqual,seString")
				case *seLParen:
					E("pos", p, "baseExprParse sequence error:seDefine,seString")
				case *seLBrack:
					E("pos", p, "baseExprParse sequence error:seLBrack,seString")
				case *seLBrace:
					E("pos", p, "baseExprParse sequence error:seLBrace,seString")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine,seString")
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen,seString")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack,seString")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace,seString")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList,seString")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList,seString")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList,seString")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign,seString")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign,seString")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign,seString")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign,seString")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign,seString")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign,seString")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign,seString")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign,seString")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign,seString")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign,seString")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign,seString")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign,seString")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
		case '+':
			ce := &seAdd{value: li[p : p+1]}
			p = p + 1
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					cur.bottomright(ce)
					pq(ce)
					cur = ce
				case *seFloat:
					cur.bottomright(ce)
					cur = ce
				case *seString:
					cur.bottomright(ce)
					cur = ce
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes, seAdd")
				case *seByte:
					cur.bottomright(ce)
					cur = ce
				case *seUchar:
					cur.bottomright(ce)
					cur = ce
				case *seTime:
					cur.bottomright(ce)
					cur = ce
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool, seAdd")
				case *seIdent:
					cur.bottomright(ce)
					cur = ce
				case *seAdd:
					E("pos", p, "baseExprParse sequence error:seAdd, seAdd")
				case *seSub:
					E("pos", p, "baseExprParse sequence error:seSub,seAdd")
				case *seMul:
					E("pos", p, "baseExprParse sequence error:seMul,seAdd")
				case *seQuo:
					E("pos", p, "baseExprParse sequence error:seQuo,seAdd")
				case *seRem:
					E("pos", p, "baseExprParse sequence error:seRem,seAdd")
				case *seAnd:
					E("pos", p, "baseExprParse sequence error:seAnd,seAdd")
				case *seOr:
					E("pos", p, "baseExprParse sequence error:seOr,seAdd")
				case *seXor:
					E("pos", p, "baseExprParse sequence error:seXor,seAdd")
				case *seShl:
					E("pos", p, "baseExprParse sequence error:seShl,seAdd")
				case *seShr:
					E("pos", p, "baseExprParse sequence error:seShr,seAdd")
				case *seAndNot:
					E("pos", p, "baseExprParse sequence error:seAndNot,seAdd")
				case *seLAnd:
					E("pos", p, "baseExprParse sequence error:seLAnd,seAdd")
				case *seLOr:
					E("pos", p, "baseExprParse sequence error:seLOr,seAdd")
				case *seLNot:
					E("pos", p, "baseExprParse sequence error:seLNot,seAdd")
				case *seEqual:
					E("pos", p, "baseExprParse sequence error:seEqual,seAdd")
				case *seLess:
					E("pos", p, "baseExprParse sequence error:seLess,seAdd")
				case *seLessEqual:
					E("pos", p, "baseExprParse sequence error:seLessEqual,seAdd")
				case *seGreater:
					E("pos", p, "baseExprParse sequence error:seGreater,seAdd")
				case *seGreaterEqual:
					E("pos", p, "baseExprParse sequence error:seGreaterEqual,seAdd")
				case *seNotEqual:
					E("pos", p, "baseExprParse sequence error:seNotEqual,seAdd")
				case *seLParen:
					E("pos", p, "baseExprParse sequence error:seLParam,seAdd")
				case *seLBrack:
					E("pos", p, "baseExprParse sequence error:seLBrack,seAdd")
				case *seLBrace:
					E("pos", p, "baseExprParse sequence error:seLBrace,seAdd")
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen,seAdd")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack,seAdd")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace,seAdd")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList,seAdd")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList,seAdd")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList,seAdd")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine,seAdd")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign,seAdd")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign,seAdd")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign,seAdd")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign,seAdd")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign,seAdd")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign,seAdd")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign,seAdd")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign,seAdd")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign,seAdd")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign,seAdd")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign,seAdd")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign,seAdd")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
			//=
		case '-':
			ce := &seSub{value: li[p : p+1]}
			p = p + 1
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					cur.bottomright(ce)
					cur = ce
				case *seFloat:
					cur.bottomright(ce)
					cur = ce
				case *seString:
					cur.bottomright(ce)
					cur = ce
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes,seSub")
				case *seByte:
					cur.bottomright(ce)
					cur = ce
				case *seUchar:
					cur.bottomright(ce)
					cur = ce
				case *seTime:
					cur.bottomright(ce)
					cur = ce
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool,seSub")
				case *seIdent:
					cur.bottomright(ce)
					cur = ce
				case *seAdd:
					E("pos", p, "baseExprParse sequence error:seAdd, seSub")
				case *seSub:
					E("pos", p, "baseExprParse sequence error:seSub, seSub")
				case *seMul:
					E("pos", p, "baseExprParse sequence error:seMul, seSub")
				case *seQuo:
					E("pos", p, "baseExprParse sequence error:seQuo, seSub")
				case *seRem:
					E("pos", p, "baseExprParse sequence error:seRem, seSub")
				case *seAnd:
					E("pos", p, "baseExprParse sequence error:seAnd, seSub")
				case *seOr:
					E("pos", p, "baseExprParse sequence error:seOr, seSub")
				case *seXor:
					E("pos", p, "baseExprParse sequence error:seXor, seSub")
				case *seShl:
					E("pos", p, "baseExprParse sequence error:seShl, seSub")
				case *seShr:
					E("pos", p, "baseExprParse sequence error:seShr, seSub")
				case *seAndNot:
					E("pos", p, "baseExprParse sequence error:seAndNot, seSub")
				case *seLAnd:
					E("pos", p, "baseExprParse sequence error:seLAnd, seSub")
				case *seLOr:
					E("pos", p, "baseExprParse sequence error:seLOr, seSub")
				case *seLNot:
					E("pos", p, "baseExprParse sequence error:seLNot, seSub")
				case *seEqual:
					E("pos", p, "baseExprParse sequence error:seEqual, seSub")
				case *seLess:
					E("pos", p, "baseExprParse sequence error:seLess, seSub")
				case *seLessEqual:
					E("pos", p, "baseExprParse sequence error:seLessEqual, seSub")
				case *seGreater:
					E("pos", p, "baseExprParse sequence error:seGreater, seSub")
				case *seGreaterEqual:
					E("pos", p, "baseExprParse sequence error:seGreaterEqual, seSub")
				case *seNotEqual:
					E("pos", p, "baseExprParse sequence error:seNotEqual, seSub")
				case *seLParen:
					E("pos", p, "baseExprParse sequence error:seLParam, seSub")
				case *seLBrack:
					E("pos", p, "baseExprParse sequence error:seLBrack, seSub")
				case *seLBrace:
					E("pos", p, "baseExprParse sequence error:seLBrace, seSub")
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen, seSub")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack, seSub")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace, seSub")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList, seSub")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList, seSub")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList, seSub")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine, seSub")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign, seSub")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign, seSub")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign, seSub")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign, seSub")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign, seSub")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign, seSub")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign, seSub")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign, seSub")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign, seSub")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign, seSub")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign, seSub")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign, seSub")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
			//=
		case '*':
			if p+1 < len(li) && li[p+1] == '*' {
				ce := &seMulMul{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						cur.bottomright(ce)
						cur = ce
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seMulMul")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seMulMul")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						cur.bottomright(ce)
						cur = ce
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seMulMul")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seMulMul")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seMulMul")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seMulMul")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seMulMul")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seMulMul")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seMulMul")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seMulMul")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seMulMul")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seMulMul")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seMulMul")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seMulMul")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seMulMul")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seMulMul")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seMulMul")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seMulMul")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seMulMul")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seMulMul")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seMulMul")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seMulMul")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seMulMul")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seMulMul")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seMulMul")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seMulMul")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seMulMul")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seMulMul")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seMulMul")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seMulMul")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seMulMul")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seMulMul")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seMulMul")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seMulMul")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seMulMul")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seMulMul")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seMulMul")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seMulMul")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seMulMul")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seMulMul")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seMulMul")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seMulMul")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seMulMul")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seMulMul")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seMulMul")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				ce := &seMul{value: li[p : p+1]}
				p = p + 1
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						cur.bottomright(ce)
						cur = ce
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seMul")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seMul")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						cur.bottomright(ce)
						cur = ce
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seMul")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seMul")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seMul")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seMul")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seMul")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seMul")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seMul")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seMul")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seMul")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seMul")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seMul")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seMul")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seMul")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seMul")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seMul")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seMul")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seMul")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seMul")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seMul")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seMul")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seMul")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seMul")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seMul")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seMul")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seMul")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seMul")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seMul")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seMul")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seMul")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seMul")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seMul")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seMul")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seMul")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seMul")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seMul")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seMul")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seMul")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seMul")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seMul")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seMul")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seMul")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seMul")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seMul")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			}
			//=
		case '/':
			ce := &seMul{value: li[p : p+1]}
			p = p + 1
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					cur.bottomright(ce)
					cur = ce
				case *seFloat:
					cur.bottomright(ce)
					cur = ce
				case *seString:
					E("pos", p, "baseExprParse sequence error:seString, seQuo")
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes,seQuo")
				case *seByte:
					cur.bottomright(ce)
					cur = ce
				case *seUchar:
					cur.bottomright(ce)
					cur = ce
				case *seTime:
					cur.bottomright(ce)
					cur = ce
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool,seQuo")
				case *seIdent:
					cur.bottomright(ce)
					cur = ce
				case *seAdd:
					E("pos", p, "baseExprParse sequence error:seAdd, seQuo")
				case *seSub:
					E("pos", p, "baseExprParse sequence error:seSub, seQuo")
				case *seMul:
					E("pos", p, "baseExprParse sequence error:seMul, seQuo")
				case *seQuo:
					E("pos", p, "baseExprParse sequence error:seQuo, seQuo")
				case *seRem:
					E("pos", p, "baseExprParse sequence error:seRem, seQuo")
				case *seAnd:
					E("pos", p, "baseExprParse sequence error:seAnd, seQuo")
				case *seOr:
					E("pos", p, "baseExprParse sequence error:seOr, seQuo")
				case *seXor:
					E("pos", p, "baseExprParse sequence error:seXor, seQuo")
				case *seShl:
					E("pos", p, "baseExprParse sequence error:seShl, seQuo")
				case *seShr:
					E("pos", p, "baseExprParse sequence error:seShr, seQuo")
				case *seAndNot:
					E("pos", p, "baseExprParse sequence error:seAndNot, seQuo")
				case *seLAnd:
					E("pos", p, "baseExprParse sequence error:seLAnd, seQuo")
				case *seLOr:
					E("pos", p, "baseExprParse sequence error:seLOr, seQuo")
				case *seLNot:
					E("pos", p, "baseExprParse sequence error:seLNot, seQuo")
				case *seEqual:
					E("pos", p, "baseExprParse sequence error:seEqual, seQuo")
				case *seLess:
					E("pos", p, "baseExprParse sequence error:seLess, seQuo")
				case *seLessEqual:
					E("pos", p, "baseExprParse sequence error:seLessEqual, seQuo")
				case *seGreater:
					E("pos", p, "baseExprParse sequence error:seGreater, seQuo")
				case *seGreaterEqual:
					E("pos", p, "baseExprParse sequence error:seGreaterEqual, seQuo")
				case *seNotEqual:
					E("pos", p, "baseExprParse sequence error:seNotEqual, seQuo")
				case *seLParen:
					E("pos", p, "baseExprParse sequence error:seLParam, seQuo")
				case *seLBrack:
					E("pos", p, "baseExprParse sequence error:seLBrack, seQuo")
				case *seLBrace:
					E("pos", p, "baseExprParse sequence error:seLBrace, seQuo")
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen, seQuo")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack, seQuo")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace, seQuo")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList, seQuo")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList, seQuo")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList, seQuo")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine, seQuo")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign, seQuo")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign, seQuo")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign, seQuo")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign, seQuo")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign, seQuo")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign, seQuo")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign, seQuo")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign, seQuo")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign, seQuo")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign, seQuo")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign, seQuo")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign, seQuo")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
			//=
		case '%':
			ce := &seRem{value: li[p : p+1]}
			p = p + 1
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					cur.bottomright(ce)
					cur = ce
				case *seFloat:
					cur.bottomright(ce)
					cur = ce
				case *seString:
					E("pos", p, "baseExprParse sequence error:seString, seRem")
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes,seRem")
				case *seByte:
					cur.bottomright(ce)
					cur = ce
				case *seUchar:
					cur.bottomright(ce)
					cur = ce
				case *seTime:
					E("pos", p, "baseExprParse sequence error:seTime,seRem")
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool,seRem")
				case *seIdent:
					cur.bottomright(ce)
					cur = ce
				case *seAdd:
					E("pos", p, "baseExprParse sequence error:seAdd, seRem")
				case *seSub:
					E("pos", p, "baseExprParse sequence error:seSub, seRem")
				case *seMul:
					E("pos", p, "baseExprParse sequence error:seMul, seRem")
				case *seQuo:
					E("pos", p, "baseExprParse sequence error:seQuo, seRem")
				case *seRem:
					E("pos", p, "baseExprParse sequence error:seRem, seRem")
				case *seAnd:
					E("pos", p, "baseExprParse sequence error:seAnd, seRem")
				case *seOr:
					E("pos", p, "baseExprParse sequence error:seOr, seRem")
				case *seXor:
					E("pos", p, "baseExprParse sequence error:seXor, seRem")
				case *seShl:
					E("pos", p, "baseExprParse sequence error:seShl, seRem")
				case *seShr:
					E("pos", p, "baseExprParse sequence error:seShr, seRem")
				case *seAndNot:
					E("pos", p, "baseExprParse sequence error:seAndNot, seRem")
				case *seLAnd:
					E("pos", p, "baseExprParse sequence error:seLAnd, seRem")
				case *seLOr:
					E("pos", p, "baseExprParse sequence error:seLOr, seRem")
				case *seLNot:
					E("pos", p, "baseExprParse sequence error:seLNot, seRem")
				case *seEqual:
					E("pos", p, "baseExprParse sequence error:seEqual, seRem")
				case *seLess:
					E("pos", p, "baseExprParse sequence error:seLess, seRem")
				case *seLessEqual:
					E("pos", p, "baseExprParse sequence error:seLessEqual, seRem")
				case *seGreater:
					E("pos", p, "baseExprParse sequence error:seGreater, seRem")
				case *seGreaterEqual:
					E("pos", p, "baseExprParse sequence error:seGreaterEqual, seRem")
				case *seNotEqual:
					E("pos", p, "baseExprParse sequence error:seNotEqual, seRem")
				case *seLParen:
					E("pos", p, "baseExprParse sequence error:seLParam, seRem")
				case *seLBrack:
					E("pos", p, "baseExprParse sequence error:seLBrack, seRem")
				case *seLBrace:
					E("pos", p, "baseExprParse sequence error:seLBrace, seRem")
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen, seRem")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack, seRem")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace, seRem")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList, seRem")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList, seRem")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList, seRem")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine, seRem")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign, seRem")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign, seRem")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign, seRem")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign, seRem")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign, seRem")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign, seRem")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign, seRem")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign, seRem")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign, seRem")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign, seRem")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign, seRem")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign, seRem")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
			//=
		case '&':
			if p+1 < len(li) && li[p+1] == '^' {
				ce := &seAndNot{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seAndNot")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seAndNot")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seAndNot")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seAndNot")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seAndNot")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seAndNot")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seAndNot")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seAndNot")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seAndNot")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seAndNot")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seAndNot")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seAndNot")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seAndNot")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seAndNot")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seAndNot")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seAndNot")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seAndNot")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seAndNot")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seAndNot")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seAndNot")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seAndNot")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seAndNot")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seAndNot")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seAndNot")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seAndNot")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seAndNot")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seAndNot")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seAndNot")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seAndNot")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seAndNot")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seAndNot")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seAndNot")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seAndNot")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seAndNot")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seAndNot")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seAndNot")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seAndNot")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seAndNot")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seAndNot")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seAndNot")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seAndNot")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seAndNot")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seAndNot")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seAndNot")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seAndNot")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seAndNot")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seAndNot")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else if p+1 < len(li) && li[p+1] == '&' {
				ce := &seLAnd{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seLAnd")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seLAnd")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seAndNot")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seAndNot")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seAndNot")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seLAnd")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seLAnd")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seLAnd")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seLAnd")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seLAnd")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seLAnd")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seLAnd")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seLAnd")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seLAnd")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seLAnd")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seLAnd")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seLAnd")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seLAnd")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seLAnd")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seLAnd")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seLAnd")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seLAnd")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seLAnd")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seLAnd")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seLAnd")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seLAnd")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seLAnd")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seLAnd")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seLAnd")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seLAnd")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seLAnd")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seLAnd")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seLAnd")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seLAnd")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seLAnd")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seLAnd")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seLAnd")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seLAnd")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seLAnd")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seLAnd")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seLAnd")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seLAnd")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seLAnd")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seLAnd")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seLAnd")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seLAnd")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seLAnd")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				ce := &seAnd{value: li[p : p+1]}
				p = p + 1
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seAnd")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seAnd")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seAndNot")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seAndNot")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seAndNot")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seAnd")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seAnd")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seAnd")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seAnd")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seAnd")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seAnd")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seAnd")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seAnd")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seAnd")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seAnd")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seAnd")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seAnd")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seAnd")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seAnd")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seAnd")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seAnd")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seAnd")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seAnd")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seAnd")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seAnd")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seAnd")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seAnd")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seAnd")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seAnd")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seAnd")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seAnd")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seAnd")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seAnd")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seAnd")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seAnd")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seAnd")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seAnd")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seAnd")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seAnd")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seAnd")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seAnd")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seAnd")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seAnd")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seAnd")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seAnd")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seAnd")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seAnd")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			}
			//^=
			//=
		case '|':
			if p+1 < len(li) && li[p+1] == '|' {
				ce := &seLOr{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seLor")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seLor")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seLor")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seLor")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seLor")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seLor")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seLor")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seLor")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seLor")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seLor")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seLor")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seLor")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seLor")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seLor")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seLor")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seLor")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seLor")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seLor")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seLor")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seLor")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seLor")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seLor")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seLor")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seLor")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seLor")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seLor")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seLor")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seLor")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seLor")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seLor")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seLor")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seLor")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seLor")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seLor")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seLor")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seLor")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seLor")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seLor")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seLor")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seLor")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seLor")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seLor")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seLor")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seLor")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seLor")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seLor")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seLor")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				ce := &seOr{value: li[p : p+1]}
				p = p + 1
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seOr")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seOr")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seOr")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seOr")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seOr")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seOr")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seOr")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seOr")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seOr")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seOr")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seOr")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seOr")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seOr")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seOr")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seOr")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seOr")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seOr")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seOr")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seOr")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seOr")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seOr")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seOr")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seOr")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seOr")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seOr")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seOr")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seOr")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seOr")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seOr")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seOr")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seOr")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seOr")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seOr")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seOr")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seOr")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seOr")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seOr")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seOr")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seOr")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seOr")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seOr")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seOr")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seOr")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seOr")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seOr")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seOr")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seOr")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			}
			//=
		case '^':
			ce := &seXor{value: li[p : p+1]}
			p = p + 1
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					cur.bottomright(ce)
					cur = ce
				case *seFloat:
					E("pos", p, "baseExprParse sequence error:seString, seXor")
				case *seString:
					E("pos", p, "baseExprParse sequence error:seString, seXor")
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes,seXor")
				case *seByte:
					cur.bottomright(ce)
					cur = ce
				case *seUchar:
					cur.bottomright(ce)
					cur = ce
				case *seTime:
					E("pos", p, "baseExprParse sequence error:seTime,seXor")
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool,seXor")
				case *seIdent:
					cur.bottomright(ce)
					cur = ce
				case *seAdd:
					E("pos", p, "baseExprParse sequence error:seAdd, seXor")
				case *seSub:
					E("pos", p, "baseExprParse sequence error:seSub, seXor")
				case *seMul:
					E("pos", p, "baseExprParse sequence error:seMul, seXor")
				case *seQuo:
					E("pos", p, "baseExprParse sequence error:seQuo, seXor")
				case *seRem:
					E("pos", p, "baseExprParse sequence error:seRem, seXor")
				case *seAnd:
					E("pos", p, "baseExprParse sequence error:seAnd, seXor")
				case *seOr:
					E("pos", p, "baseExprParse sequence error:seOr, seXor")
				case *seXor:
					E("pos", p, "baseExprParse sequence error:seXor, seXor")
				case *seShl:
					E("pos", p, "baseExprParse sequence error:seShl, seXor")
				case *seShr:
					E("pos", p, "baseExprParse sequence error:seShr, seXor")
				case *seAndNot:
					E("pos", p, "baseExprParse sequence error:seAndNot, seXor")
				case *seLAnd:
					E("pos", p, "baseExprParse sequence error:seLAnd, seXor")
				case *seLOr:
					E("pos", p, "baseExprParse sequence error:seLOr, seXor")
				case *seLNot:
					E("pos", p, "baseExprParse sequence error:seLNot, seXor")
				case *seEqual:
					E("pos", p, "baseExprParse sequence error:seEqual, seXor")
				case *seLess:
					E("pos", p, "baseExprParse sequence error:seLess, seXor")
				case *seLessEqual:
					E("pos", p, "baseExprParse sequence error:seLessEqual, seXor")
				case *seGreater:
					E("pos", p, "baseExprParse sequence error:seGreater, seXor")
				case *seGreaterEqual:
					E("pos", p, "baseExprParse sequence error:seGreaterEqual, seXor")
				case *seNotEqual:
					E("pos", p, "baseExprParse sequence error:seNotEqual, seXor")
				case *seLParen:
					E("pos", p, "baseExprParse sequence error:seLParam, seXor")
				case *seLBrack:
					E("pos", p, "baseExprParse sequence error:seLBrack, seXor")
				case *seLBrace:
					E("pos", p, "baseExprParse sequence error:seLBrace, seXor")
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen, seXor")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack, seXor")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace, seXor")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList, seXor")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList, seXor")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList, seXor")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine, seXor")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign, seXor")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign, seXor")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign, seXor")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign, seXor")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign, seXor")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign, seXor")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign, seXor")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign, seXor")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign, seXor")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign, seXor")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign, seXor")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign, seXor")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
			//=",
		case '<':
			if p+1 < len(li) && li[p+1] == '<' {
				ce := &seXor{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seXor")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seXor")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seOr")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seOr")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seOr")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seXor")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seXor")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seXor")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seXor")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seXor")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seXor")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seXor")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seXor")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seXor")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seXor")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seXor")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seXor")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seXor")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seXor")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seXor")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seXor")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seXor")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seXor")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seXor")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seXor")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seXor")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seXor")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seXor")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seXor")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seXor")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seXor")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seXor")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seXor")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seXor")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seXor")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seXor")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seXor")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seXor")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seXor")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seXor")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seXor")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seXor")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seXor")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seXor")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seXor")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seXor")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seXor")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else if p+1 < len(li) && li[p+1] == '=' {
				ce := &seLessEqual{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seLessEqual")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seLessEqual")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seLessEqual")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seLessEqual")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seLessEqual")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seLessEqual")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seLessEqual")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seLessEqual")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seLessEqual")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seLessEqual")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seLessEqual")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seLessEqual")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seLessEqual")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seLessEqual")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seLessEqual")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seLessEqual")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seLessEqual")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seLessEqual")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seLessEqual")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seLessEqual")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seLessEqual")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seLessEqual")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seLessEqual")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seLessEqual")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seLessEqual")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seLessEqual")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seLessEqual")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seLessEqual")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seLessEqual")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seLessEqual")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seLessEqual")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seLessEqual")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seLessEqual")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seLessEqual")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seLessEqual")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seLessEqual")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seLessEqual")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seLessEqual")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seLessEqual")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seLessEqual")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seLessEqual")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seLessEqual")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seLessEqual")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seLessEqual")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seLessEqual")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seLessEqual")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seLessEqual")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				ce := &seLess{value: li[p : p+1]}
				p = p + 1
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seLess")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seLess")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seOr")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seOr")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seOr")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seLess")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seLess")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seLess")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seLess")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seLess")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seLess")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seLess")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seLess")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seLess")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seLess")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seLess")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seLess")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seLess")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seLess")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seLess")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seLess")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seLess")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seLess")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seLess")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seLess")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seLess")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seLess")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seLess")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seLess")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seLess")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seLess")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seLess")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seLess")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seLess")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seLess")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seLess")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seLess")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seLess")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seLess")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seLess")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seLess")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seLess")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seLess")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seLess")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seLess")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seLess")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seLess")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			}
			//<=
		case '>':
			if p+1 < len(li) && li[p+1] == '<' {
				ce := &seShr{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seShr")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seShr")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seShr")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seShr")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seShr")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seShr")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seShr")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seShr")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seShr")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seShr")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seShr")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seShr")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seShr")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seShr")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seShr")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seShr")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seShr")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seShr")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seShr")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seShr")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seShr")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seShr")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seShr")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seShr")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seShr")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seShr")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seShr")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seShr")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seShr")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seShr")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seShr")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seShr")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seShr")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seShr")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seShr")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seShr")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seShr")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seShr")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seShr")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seShr")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seShr")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seShr")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seShr")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seShr")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seShr")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seShr")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seShr")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else if p+1 < len(li) && li[p+1] == '=' {
				ce := &seGreaterEqual{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seGreaterEqual")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seGreaterEqual")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes,seGreaterEqual")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime,seGreaterEqual")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool,seGreaterEqual")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seGreaterEqual")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seGreaterEqual")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seGreaterEqual")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seGreaterEqual")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seGreaterEqual")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seGreaterEqual")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seGreaterEqual")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seGreaterEqual")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seGreaterEqual")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seGreaterEqual")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seGreaterEqual")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seGreaterEqual")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seGreaterEqual")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seGreaterEqual")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seGreaterEqual")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seGreaterEqual")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seGreaterEqual")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seGreaterEqual")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seGreaterEqual")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seGreaterEqual")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seGreaterEqual")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seGreaterEqual")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seGreaterEqual")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seGreaterEqual")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seGreaterEqual")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seGreaterEqual")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seGreaterEqual")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seGreaterEqual")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seGreaterEqual")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seGreaterEqual")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seGreaterEqual")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seGreaterEqual")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seGreaterEqual")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seGreaterEqual")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seGreaterEqual")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seGreaterEqual")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seGreaterEqual")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seGreaterEqual")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seGreaterEqual")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seGreaterEqual")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seGreaterEqual")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seGreaterEqual")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				ce := &seGreater{value: li[p : p+1]}
				p = p + 1
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seGreater")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seGreater")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes, seGreater")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime, seGreater")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool, seGreater")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seGreater")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seGreater")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seGreater")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seGreater")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seGreater")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seGreater")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seGreater")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seGreater")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seGreater")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seGreater")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seGreater")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seGreater")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seGreater")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seGreater")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seGreater")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seGreater")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seGreater")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seGreater")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seGreater")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seGreater")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seGreater")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seGreater")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seGreater")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seGreater")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seGreater")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seGreater")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seGreater")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seGreater")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seGreater")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seGreater")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seGreater")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seGreater")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seGreater")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seGreater")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seGreater")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seGreater")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seGreater")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seGreater")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seGreater")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seGreater")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seGreater")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seGreater")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			}
			//>=
		case '=':
			if p+1 < len(li) && li[p+1] == '=' {
				ce := &seEqual{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seEqual")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seEqual")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes, seEqual")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime, seEqual")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool, seEqual")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seEqual")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seEqual")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seEqual")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seEqual")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seEqual")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seEqual")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seEqual")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seEqual")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seEqual")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seEqual")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seEqual")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seEqual")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seEqual")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seEqual")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seEqual")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seEqual")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seEqual")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seEqual")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seEqual")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seEqual")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seEqual")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seEqual")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seEqual")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seEqual")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seEqual")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seEqual")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seEqual")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seEqual")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seEqual")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seEqual")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seEqual")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seEqual")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seEqual")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seEqual")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seEqual")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seEqual")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seEqual")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seEqual")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seEqual")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seEqual")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seEqual")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seEqual")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				E("pos", p, "baseExprParse sequence error:= assign not allowed")
			}
		case '!':
			if p+1 < len(li) && li[p+1] == '=' {
				ce := &seNotEqual{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seNotEqual")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seNotEqual")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes, seNotEqual")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime, seNotEqual")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool, seNotEqual")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seNotEqual")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seNotEqual")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seNotEqual")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seNotEqual")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seNotEqual")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seNotEqual")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seNotEqual")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seNotEqual")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seNotEqual")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seNotEqual")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seNotEqual")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seNotEqual")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seNotEqual")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seNotEqual")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seNotEqual")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seNotEqual")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seNotEqual")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seNotEqual")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seNotEqual")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seNotEqual")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seNotEqual")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seNotEqual")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seNotEqual")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seNotEqual")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seNotEqual")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seNotEqual")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seNotEqual")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seNotEqual")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seNotEqual")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seNotEqual")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seNotEqual")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seNotEqual")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seNotEqual")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seNotEqual")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seNotEqual")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seNotEqual")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seNotEqual")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seNotEqual")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seNotEqual")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seNotEqual")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seNotEqual")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seNotEqual")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				ce := &seLNot{value: li[p : p+1]}
				p = p + 1
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seLNot")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seLNot")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes, seLNot")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime, seLNot")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool, seLNot")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seLNot")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seLNot")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seLNot")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seLNot")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seLNot")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seLNot")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seLNot")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seLNot")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seLNot")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seLNot")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seLNot")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seLNot")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seLNot")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seLNot")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seLNot")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seLNot")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seLNot")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seLNot")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seLNot")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seLNot")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seLNot")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seLNot")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seLNot")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seLNot")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seLNot")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seLNot")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seLNot")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seLNot")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seLNot")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seLNot")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seLNot")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seLNot")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seLNot")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seLNot")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seLNot")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seLNot")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seLNot")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seLNot")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seLNot")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seLNot")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seLNot")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seLNot")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			}
			//=",
		case ':': //ident:expr; ident:inherit{}; aa{inherit,sdkdslf,dsaf,sdfds,adsfdf}
			if p+1 < len(li) && li[p+1] == '=' {
				ce := &seNotEqual{value: li[p : p+2]}
				p = p + 2
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seNotEqual")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seNotEqual")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes, seNotEqual")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime, seNotEqual")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool, seNotEqual")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seNotEqual")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seNotEqual")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seNotEqual")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seNotEqual")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seNotEqual")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seNotEqual")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seNotEqual")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seNotEqual")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seNotEqual")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seNotEqual")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seNotEqual")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seNotEqual")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seNotEqual")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seNotEqual")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seNotEqual")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seNotEqual")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seNotEqual")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seNotEqual")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seNotEqual")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seNotEqual")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seNotEqual")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seNotEqual")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seNotEqual")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seNotEqual")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seNotEqual")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seNotEqual")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seNotEqual")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seNotEqual")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seNotEqual")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seNotEqual")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seNotEqual")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seNotEqual")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seNotEqual")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seNotEqual")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seNotEqual")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seNotEqual")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seNotEqual")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seNotEqual")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seNotEqual")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seNotEqual")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seNotEqual")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seNotEqual")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				E("pos", p, "baseExprParse sequence error:no seAssign")
			}
			//=",
		case '.':
			E("pos", p, "baseExprParse sequence error:no seDot")
			//...",
		case '(':
			ce := &seLParen{value: li[p : p+1]}
			p = p + 1
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					cur.bottomright(ce)
					cur = ce
				case *seFloat:
					E("pos", p, "baseExprParse sequence error:seString, seLParen")
				case *seString:
					E("pos", p, "baseExprParse sequence error:seString, seLParen")
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes, seLParen")
				case *seByte:
					cur.bottomright(ce)
					cur = ce
				case *seUchar:
					cur.bottomright(ce)
					cur = ce
				case *seTime:
					E("pos", p, "baseExprParse sequence error:seTime, seLParen")
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool, seLParen")
				case *seIdent:
					cur.bottomright(ce)
					cur = ce
				case *seAdd:
					E("pos", p, "baseExprParse sequence error:seAdd, seLParen")
				case *seSub:
					E("pos", p, "baseExprParse sequence error:seSub, seLParen")
				case *seMul:
					E("pos", p, "baseExprParse sequence error:seMul, seLParen")
				case *seQuo:
					E("pos", p, "baseExprParse sequence error:seQuo, seLParen")
				case *seRem:
					E("pos", p, "baseExprParse sequence error:seRem, seLParen")
				case *seAnd:
					E("pos", p, "baseExprParse sequence error:seAnd, seLParen")
				case *seOr:
					E("pos", p, "baseExprParse sequence error:seOr, seLParen")
				case *seXor:
					E("pos", p, "baseExprParse sequence error:seXor, seLParen")
				case *seShl:
					E("pos", p, "baseExprParse sequence error:seShl, seLParen")
				case *seShr:
					E("pos", p, "baseExprParse sequence error:seShr, seLParen")
				case *seAndNot:
					E("pos", p, "baseExprParse sequence error:seAndNot, seLParen")
				case *seLAnd:
					E("pos", p, "baseExprParse sequence error:seLAnd, seLParen")
				case *seLOr:
					E("pos", p, "baseExprParse sequence error:seLOr, seLParen")
				case *seLNot:
					E("pos", p, "baseExprParse sequence error:seLNot, seLParen")
				case *seEqual:
					E("pos", p, "baseExprParse sequence error:seEqual, seLParen")
				case *seLess:
					E("pos", p, "baseExprParse sequence error:seLess, seLParen")
				case *seLessEqual:
					E("pos", p, "baseExprParse sequence error:seLessEqual, seLParen")
				case *seGreater:
					E("pos", p, "baseExprParse sequence error:seGreater, seLParen")
				case *seGreaterEqual:
					E("pos", p, "baseExprParse sequence error:seGreaterEqual, seLParen")
				case *seNotEqual:
					E("pos", p, "baseExprParse sequence error:seNotEqual, seLParen")
				case *seLParen:
					E("pos", p, "baseExprParse sequence error:seLParam, seLParen")
				case *seLBrack:
					E("pos", p, "baseExprParse sequence error:seLBrack, seLParen")
				case *seLBrace:
					E("pos", p, "baseExprParse sequence error:seLBrace, seLParen")
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen, seLParen")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack, seLParen")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace, seLParen")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList, seLParen")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList, seLParen")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList, seLParen")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine, seLParen")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign, seLParen")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign, seLParen")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign, seLParen")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign, seLParen")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign, seLParen")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign, seLParen")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign, seLParen")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign, seLParen")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign, seLParen")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign, seLParen")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign, seLParen")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign, seLParen")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
		case '[':
			E("pos", p, "baseExprParse sequence error:no seLBrack")
		case '{':
			E("pos", p, "baseExprParse sequence error:no seLBrace")
		case ')':
			ce := &seRParen{value: li[p : p+1]}
			p = p + 1
			if cur == nil {
				cur = ce
			} else {
				switch cur.(type) {
				case *seInt:
					cur.bottomright(ce)
					cur = ce
				case *seFloat:
					E("pos", p, "baseExprParse sequence error:seString, seRParen")
				case *seString:
					E("pos", p, "baseExprParse sequence error:seString, seRParen")
				case *seBytes:
					E("pos", p, "baseExprParse sequence error:seBytes, seRParen")
				case *seByte:
					cur.bottomright(ce)
					cur = ce
				case *seUchar:
					cur.bottomright(ce)
					cur = ce
				case *seTime:
					E("pos", p, "baseExprParse sequence error:seTime, seRParen")
				case *seBool:
					E("pos", p, "baseExprParse sequence error:seBool, seRParen")
				case *seIdent:
					cur.bottomright(ce)
					cur = ce
				case *seAdd:
					E("pos", p, "baseExprParse sequence error:seAdd, seRParen")
				case *seSub:
					E("pos", p, "baseExprParse sequence error:seSub, seRParen")
				case *seMul:
					E("pos", p, "baseExprParse sequence error:seMul, seRParen")
				case *seQuo:
					E("pos", p, "baseExprParse sequence error:seQuo, seRParen")
				case *seRem:
					E("pos", p, "baseExprParse sequence error:seRem, seRParen")
				case *seAnd:
					E("pos", p, "baseExprParse sequence error:seAnd, seRParen")
				case *seOr:
					E("pos", p, "baseExprParse sequence error:seOr, seRParen")
				case *seXor:
					E("pos", p, "baseExprParse sequence error:seXor, seRParen")
				case *seShl:
					E("pos", p, "baseExprParse sequence error:seShl, seRParen")
				case *seShr:
					E("pos", p, "baseExprParse sequence error:seShr, seRParen")
				case *seAndNot:
					E("pos", p, "baseExprParse sequence error:seAndNot, seRParen")
				case *seLAnd:
					E("pos", p, "baseExprParse sequence error:seLAnd, seRParen")
				case *seLOr:
					E("pos", p, "baseExprParse sequence error:seLOr, seRParen")
				case *seLNot:
					E("pos", p, "baseExprParse sequence error:seLNot, seRParen")
				case *seEqual:
					E("pos", p, "baseExprParse sequence error:seEqual, seRParen")
				case *seLess:
					E("pos", p, "baseExprParse sequence error:seLess, seRParen")
				case *seLessEqual:
					E("pos", p, "baseExprParse sequence error:seLessEqual, seRParen")
				case *seGreater:
					E("pos", p, "baseExprParse sequence error:seGreater, seRParen")
				case *seGreaterEqual:
					E("pos", p, "baseExprParse sequence error:seGreaterEqual, seRParen")
				case *seNotEqual:
					E("pos", p, "baseExprParse sequence error:seNotEqual, seRParen")
				case *seLParen:
					E("pos", p, "baseExprParse sequence error:seLParam, seRParen")
				case *seLBrack:
					E("pos", p, "baseExprParse sequence error:seLBrack, seRParen")
				case *seLBrace:
					E("pos", p, "baseExprParse sequence error:seLBrace, seRParen")
				case *seRParen:
					E("pos", p, "baseExprParse sequence error:seRParen, seRParen")
				case *seRBrack:
					E("pos", p, "baseExprParse sequence error:seRBrack, seRParen")
				case *seRBrace:
					E("pos", p, "baseExprParse sequence error:seRBrace, seRParen")
				case *seParenList:
					E("pos", p, "baseExprParse sequence error:seParenList, seRParen")
				case *seBrackList:
					E("pos", p, "baseExprParse sequence error:seBrackList, seRParen")
				case *seBraceList:
					E("pos", p, "baseExprParse sequence error:seBraceList, seRParen")
				case *seDefine:
					E("pos", p, "baseExprParse sequence error:seDefine, seRParen")
				case *seAssign:
					E("pos", p, "baseExprParse sequence error:seAssign, seRParen")
				case *seAddAssign:
					E("pos", p, "baseExprParse sequence error:seAddAssign, seRParen")
				case *seSubAssign:
					E("pos", p, "baseExprParse sequence error:seSubAssign, seRParen")
				case *seMulAssign:
					E("pos", p, "baseExprParse sequence error:seMulAssign, seRParen")
				case *seQuoAssign:
					E("pos", p, "baseExprParse sequence error:seQuoAssign, seRParen")
				case *seRemAssign:
					E("pos", p, "baseExprParse sequence error:seRemAssign, seRParen")
				case *seAndAssign:
					E("pos", p, "baseExprParse sequence error:seAndAssign, seRParen")
				case *seAndNotAssign:
					E("pos", p, "baseExprParse sequence error:seAddNotAssign, seRParen")
				case *seOrAssign:
					E("pos", p, "baseExprParse sequence error:seOrAssign, seRParen")
				case *seXorAssign:
					E("pos", p, "baseExprParse sequence error:seXorAssign, seRParen")
				case *seShlAssign:
					E("pos", p, "baseExprParse sequence error:seShlAssign, seRParen")
				case *seShrAssign:
					E("pos", p, "baseExprParse sequence error:seShrAssign, seRParen")
				//case *seComma:
				//case *sePeriod:
				//case *seSemicolon:
				//case *seColon:
				//case *seQuestion:
				//case *seBlank:
				//case *seNewline:
				//case *seTab:
				//case *seSpace:
				default:
					E("unknow type", ts(cur))
				}
			}
		case ']':
			E("pos", p, "baseExprParse sequence error:no seRBrack")
		case '}':
			E("pos", p, "baseExprParse sequence error:no seRBrace")
		case ',':
			E("pos", p, "baseExprParse sequence error:no seComma")
		case ';':
			E("pos", p, "baseExprParse sequence error:no seSemicolon")
		case '?':
			E("pos", p, "baseExprParse sequence error:no seQuestion")
		case '\r', '\n':
			pq("cur", cur, ts(cur), ts(cur.root()), cur.root())
			return cur.root(), nil
		default:
			uc, np := fu(li, p)
			if uc == '_' || identcharm[uc] {
				var identcs = []rune{uc}
				for np < len(li) {
					uc, np = fu(li, p)
					if uc >= '0' && uc <= '9' || uc == '_' || identcharm[uc] {
						identcs = append(identcs, uc)
					} else {
						break
					}
				}
				ce := &seIdent{value: li[p:np]}
				p = np
				if cur == nil {
					cur = ce
				} else {
					switch cur.(type) {
					case *seInt:
						cur.bottomright(ce)
						cur = ce
					case *seFloat:
						E("pos", p, "baseExprParse sequence error:seString, seIdent")
					case *seString:
						E("pos", p, "baseExprParse sequence error:seString, seIdent")
					case *seBytes:
						E("pos", p, "baseExprParse sequence error:seBytes, seIdent")
					case *seByte:
						cur.bottomright(ce)
						cur = ce
					case *seUchar:
						cur.bottomright(ce)
						cur = ce
					case *seTime:
						E("pos", p, "baseExprParse sequence error:seTime, seIdent")
					case *seBool:
						E("pos", p, "baseExprParse sequence error:seBool, seIdent")
					case *seIdent:
						cur.bottomright(ce)
						cur = ce
					case *seAdd:
						E("pos", p, "baseExprParse sequence error:seAdd, seIdent")
					case *seSub:
						E("pos", p, "baseExprParse sequence error:seSub, seIdent")
					case *seMul:
						E("pos", p, "baseExprParse sequence error:seMul, seIdent")
					case *seQuo:
						E("pos", p, "baseExprParse sequence error:seQuo, seIdent")
					case *seRem:
						E("pos", p, "baseExprParse sequence error:seRem, seIdent")
					case *seAnd:
						E("pos", p, "baseExprParse sequence error:seAnd, seIdent")
					case *seOr:
						E("pos", p, "baseExprParse sequence error:seOr, seIdent")
					case *seXor:
						E("pos", p, "baseExprParse sequence error:seXor, seIdent")
					case *seShl:
						E("pos", p, "baseExprParse sequence error:seShl, seIdent")
					case *seShr:
						E("pos", p, "baseExprParse sequence error:seShr, seIdent")
					case *seAndNot:
						E("pos", p, "baseExprParse sequence error:seAndNot, seIdent")
					case *seLAnd:
						E("pos", p, "baseExprParse sequence error:seLAnd, seIdent")
					case *seLOr:
						E("pos", p, "baseExprParse sequence error:seLOr, seIdent")
					case *seLNot:
						E("pos", p, "baseExprParse sequence error:seLNot, seIdent")
					case *seEqual:
						E("pos", p, "baseExprParse sequence error:seEqual, seIdent")
					case *seLess:
						E("pos", p, "baseExprParse sequence error:seLess, seIdent")
					case *seLessEqual:
						E("pos", p, "baseExprParse sequence error:seLessEqual, seIdent")
					case *seGreater:
						E("pos", p, "baseExprParse sequence error:seGreater, seIdent")
					case *seGreaterEqual:
						E("pos", p, "baseExprParse sequence error:seGreaterEqual, seIdent")
					case *seNotEqual:
						E("pos", p, "baseExprParse sequence error:seNotEqual, seIdent")
					case *seLParen:
						E("pos", p, "baseExprParse sequence error:seLParam, seIdent")
					case *seLBrack:
						E("pos", p, "baseExprParse sequence error:seLBrack, seIdent")
					case *seLBrace:
						E("pos", p, "baseExprParse sequence error:seLBrace, seIdent")
					case *seRParen:
						E("pos", p, "baseExprParse sequence error:seRParen, seIdent")
					case *seRBrack:
						E("pos", p, "baseExprParse sequence error:seRBrack, seIdent")
					case *seRBrace:
						E("pos", p, "baseExprParse sequence error:seRBrace, seIdent")
					case *seParenList:
						E("pos", p, "baseExprParse sequence error:seParenList, seIdent")
					case *seBrackList:
						E("pos", p, "baseExprParse sequence error:seBrackList, seIdent")
					case *seBraceList:
						E("pos", p, "baseExprParse sequence error:seBraceList, seIdent")
					case *seDefine:
						E("pos", p, "baseExprParse sequence error:seDefine, seIdent")
					case *seAssign:
						E("pos", p, "baseExprParse sequence error:seAssign, seIdent")
					case *seAddAssign:
						E("pos", p, "baseExprParse sequence error:seAddAssign, seIdent")
					case *seSubAssign:
						E("pos", p, "baseExprParse sequence error:seSubAssign, seIdent")
					case *seMulAssign:
						E("pos", p, "baseExprParse sequence error:seMulAssign, seIdent")
					case *seQuoAssign:
						E("pos", p, "baseExprParse sequence error:seQuoAssign, seIdent")
					case *seRemAssign:
						E("pos", p, "baseExprParse sequence error:seRemAssign, seIdent")
					case *seAndAssign:
						E("pos", p, "baseExprParse sequence error:seAndAssign, seIdent")
					case *seAndNotAssign:
						E("pos", p, "baseExprParse sequence error:seAddNotAssign, seIdent")
					case *seOrAssign:
						E("pos", p, "baseExprParse sequence error:seOrAssign, seIdent")
					case *seXorAssign:
						E("pos", p, "baseExprParse sequence error:seXorAssign, seIdent")
					case *seShlAssign:
						E("pos", p, "baseExprParse sequence error:seShlAssign, seIdent")
					case *seShrAssign:
						E("pos", p, "baseExprParse sequence error:seShrAssign, seIdent")
					//case *seComma:
					//case *sePeriod:
					//case *seSemicolon:
					//case *seColon:
					//case *seQuestion:
					//case *seBlank:
					//case *seNewline:
					//case *seTab:
					//case *seSpace:
					default:
						E("unknow type", ts(cur))
					}
				}
			} else {
				E("error at", p, li)
			}
		}
	}
	if el != nil {
		return el.root(), er
	} else {
		return nil, er
	}
}

// 能计算为单个值的表达式解析,如: a:=3-3/3, b=sin(3+34), return, a:={43,34343},a=["dslfd","dsklfjkd","sdklf"];
func baseSentenceParse(li []CodeChar) (e se, er error) {
	return e, er
}

/*
名字链路, 最后一个可能是名称,也可能是动词:
a.b.c
a b c
a(b,c)
a[b,c]
a{b,c}
[]a{b,c}
[]a[b,c]
[]a(b,c)
(a,b)c[d,e]
(a,b)d(e,f)
(a,b)d{e,f}
{a,b}c(a,b)
{a,b}c[a,b]
{a,b}c{a,b}
a int
a float
d=a int
(a,b)d(e,f){}
a 324
b 343 mi
a[343,34434,3434]
a[343:3434]
ident 分类:

	名词
	动词
	形容词
	副词
	数词
	代词

ident 关系集合:

	同级别
	动作
	状态

{
sdfk dfdsf dsfdsf
dsafsf dsfs dsfsf
}

func dslflks dsfdsf dsfsaf dsfdsf {

var aaa 133
var bbb "jlkdsfjkldsf"

	var(ident, any) {
		env.set(ident.String(), any)
	}

}
*/
func sentenceParse(li []CodeChar) (e se, er error) {
	return e, er
}

func codeParse(code []CodeChar) (e *seList, er error) {
	// lis, _ := code2lines(code)
	// e := &seList{}
	// for _, li := range lis {
	// 	le := sentenceParse(code)
	// 	e.es = appenbd(e.es, le)
	// }
	return e, er
}

package main

import (
	"log"
)

type seAndAssign struct {
	typename    string
	value       []CodeChar
	topLeft     se
	topRight    se
	bottomLeft  se
	bottomRight se
	es          []se
	priotity    int
	name_value  map[string]se
	ExecResult  se
}

func (e *seAndAssign) tLeft() se {
	return e.topLeft
}
func (e *seAndAssign) tRight() se {
	return e.topRight
}
func (e *seAndAssign) bLeft() se {
	return e.bottomLeft
}
func (e *seAndAssign) bRight() se {
	return e.bottomRight
}

func (e *seAndAssign) topleft(ei se) {
	e.topLeft = ei
	ei.bright(e)
}
func (e *seAndAssign) topright(ei se) {
	e.topRight = ei
	ei.bleft(e)
}
func (e *seAndAssign) bottomleft(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomLeft = ei
	ei.tright(e)
}
func (e *seAndAssign) bottomright(ei se) {
	if e.bottomLeft != nil {
		ei.bottomleft(e.bottomLeft)
		e.bottomLeft = nil
	}
	e.bottomRight = nil
	e.bottomRight = ei
	ei.tleft(e)
}

func (e *seAndAssign) tleft(ei se) {
	e.topLeft = ei
}
func (e *seAndAssign) tright(ei se) {
	e.topRight = ei
}
func (e *seAndAssign) bleft(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomLeft = ei
}
func (e *seAndAssign) bright(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomRight = ei
}
func (e *seAndAssign) root() (ei se) {
	if e.bottomLeft == nil && e.bottomRight == nil {
		return e
	} else if e.bottomLeft != nil {
		return e.bottomLeft.root()
	} else if e.bottomRight != nil {
		return e.bottomRight.root()
	} else {
		E("bottom left right same time are none nil error")
	}
	return nil
}

func (e *seAndAssign) String() string {
	if e.topLeft != nil && e.topRight != nil {
		return e.topLeft.String() + string(e.value) + e.topRight.String()
	} else if e.topLeft != nil {
		return e.topLeft.String() + string(e.value)
	} else if e.topRight != nil {
		return string(e.value) + e.topRight.String()
	}
	return string(e.value)
}

func (e *seAndAssign) Value() string {
	return string(e.value)
}

func (e *seAndAssign) TypeName() string {
	return "seAndAssign"
}

func (e *seAndAssign) RParamAccept(se) bool {
	return false
}

func (e *seAndAssign) PrintTree(n ...int) {
	var ln int
	if len(n) > 0 {
		ln = n[0]
	}
	if e.topLeft != nil {
		e.topLeft.PrintTree(ln + 1)
	}
	log.Println(srp(' ', ln), s(e.value))
	if e.topRight != nil {
		e.topRight.PrintTree(ln + 1)
	}
}

func (e *seAndAssign) Exec() (eo se) {
	if e.IsVerb() {
		fo, bo := seOpFuncsByPrioritym[s(e.value)]
		if bo {
			return fo.ExecGoFunc(e, e.topLeft, e.topRight)
		} else {
			E("exec error", ts(e), e)
		}
	} else {
		fo, bo := seOpFuncsByPrioritym[e.TypeName()]
		if bo {
			return fo.ExecGoFunc(e, e.topLeft, e.topRight)
		} else {
			E("exec type error", e.TypeName(), e)
		}
	}
	return nil
}

func (e *seAndAssign) Int() int64 {
	if e.ExecResult != nil {
		return e.ExecResult.Int()
	} else {
		return sd(s(e.value))
	}
}
func (e *seAndAssign) Float() float64 {
	if e.ExecResult != nil {
		return e.ExecResult.Float()
	} else {
		return sf(s(e.value))
	}
}

func (e *seAndAssign) Bool() bool {
	if e.ExecResult != nil {
		return e.ExecResult.Bool()
	} else {
		return zb(e.value)
	}
}

func (e *seAndAssign) Str() string {
	if e.ExecResult != nil {
		return e.ExecResult.Str()
	} else {
		return string(s(e.value))
	}
}
func (e *seAndAssign) Uch() rune {
	if e.ExecResult != nil {
		return e.ExecResult.Uch()
	} else {
		return sd4(string(s(e.value)))
	}
}
func (e *seAndAssign) Byte() byte {
	if e.ExecResult != nil {
		return e.ExecResult.Byte()
	} else {
		return suu(string(s(e.value)))
	}
}

func (e *seAndAssign) IsVerb() bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	//pq("s(e.value)",s(e.value),bo,fo)
	if bo {
		//pq("len(fo.LParamAcceptm)>0 || len(fo.RParamAcceptm)",len(fo.LParamAcceptm), len(fo.RParamAcceptm))
		if len(fo.LParamAcceptm) > 0 || len(fo.RParamAcceptm) > 0 {
			return true
		}
	}
	return false
}

func (e *seAndAssign) IsLeftOpVerb() bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return len(fo.LParamAcceptm) == 0
	}
	return false
}

func (e *seAndAssign) IsRightOpVerb() bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return len(fo.RParamAcceptm) == 0
	}
	return false
}

// e and cen is sequence se;
func (e *seAndAssign) ExecResultTypeStr() (str string) {
	fo, bo := seOpFuncsByPrioritym[e.TypeName()]
	if bo {
		return tsa1(fo.ExecResult)
	}
	return ""
}

func (e *seAndAssign) LeftAccept(v se) bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		_, lb := fo.LParamAcceptm[v.TypeName()]
		return lb
	}
	return false
}

func (e *seAndAssign) RightAccept(v se) bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		//pq("Right Accept",ts(v),v.TypeName())
		_, lb := fo.RParamAcceptm[v.TypeName()]
		return lb
	}
	return false
}

func (e *seAndAssign) Priority() int {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return fo.Priority
	}
	return -1
}

func (e *seAndAssign) Parent() se {
	//pq("e.bottomLeft",e.bottomLeft, "e.bottomRight", e.bottomRight, "e.String()", e.String(), "e.TypeName()", e.TypeName())
	if e.bottomLeft != nil {
		return e.bottomLeft
	} else {
		return e.bottomRight
	}
}

func (e *seAndAssign) ResultType() se {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return fo.ExecResult
	}
	return nil
}

func (e *seAndAssign) get(name string) se {
	v, b := name_se[name]
	if b {
		return v
	}
	if e.Parent() != nil {
		return e.Parent().get(name)
	} else {
		return nil
	}
}

func (e *seAndAssign) set(name string, v se) bool {
	v, b := name_se[name]
	if b {
		name_se[name] = v
		return true
	} else {
		if e.Parent() != nil {
			return e.Parent().set(name, v)
		} else {
			return false
		}
	}
}
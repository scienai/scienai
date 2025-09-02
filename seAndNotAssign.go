package main

import (
	"log"
)

type seAndNotAssign struct {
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

func (e *seAndNotAssign) tLeft() se {
	return e.topLeft
}
func (e *seAndNotAssign) tRight() se {
	return e.topRight
}
func (e *seAndNotAssign) bLeft() se {
	return e.bottomLeft
}
func (e *seAndNotAssign) bRight() se {
	return e.bottomRight
}

func (e *seAndNotAssign) topleft(ei se) {
	e.topLeft = ei
	ei.bright(e)
}
func (e *seAndNotAssign) topright(ei se) {
	e.topRight = ei
	ei.bleft(e)
}
func (e *seAndNotAssign) bottomleft(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomLeft = ei
	ei.tright(e)
}
func (e *seAndNotAssign) bottomright(ei se) {
	if e.bottomLeft != nil {
		ei.bottomleft(e.bottomLeft)
		e.bottomLeft = nil
	}
	e.bottomRight = nil
	e.bottomRight = ei
	ei.tleft(e)
}

func (e *seAndNotAssign) tleft(ei se) {
	e.topLeft = ei
}
func (e *seAndNotAssign) tright(ei se) {
	e.topRight = ei
}
func (e *seAndNotAssign) bleft(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomLeft = ei
}
func (e *seAndNotAssign) bright(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomRight = ei
}
func (e *seAndNotAssign) root() (ei se) {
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

func (e *seAndNotAssign) String() string {
	if e.topLeft != nil && e.topRight != nil {
		return e.topLeft.String() + string(e.value) + e.topRight.String()
	} else if e.topLeft != nil {
		return e.topLeft.String() + string(e.value)
	} else if e.topRight != nil {
		return string(e.value) + e.topRight.String()
	}
	return string(e.value)
}

func (e *seAndNotAssign) Value() string {
	return string(e.value)
}

func (e *seAndNotAssign) TypeName() string {
	return "seAndNotAssign"
}

func (e *seAndNotAssign) RParamAccept(se) bool {
	return false
}

func (e *seAndNotAssign) PrintTree(n ...int) {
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

func (e *seAndNotAssign) Exec() (eo se) {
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

func (e *seAndNotAssign) Int() int64 {
	if e.ExecResult != nil {
		return e.ExecResult.Int()
	} else {
		return sd(s(e.value))
	}
}
func (e *seAndNotAssign) Float() float64 {
	if e.ExecResult != nil {
		return e.ExecResult.Float()
	} else {
		return sf(s(e.value))
	}
}

func (e *seAndNotAssign) Bool() bool {
	if e.ExecResult != nil {
		return e.ExecResult.Bool()
	} else {
		return zb(e.value)
	}
}

func (e *seAndNotAssign) Str() string {
	if e.ExecResult != nil {
		return e.ExecResult.Str()
	} else {
		return string(s(e.value))
	}
}
func (e *seAndNotAssign) Uch() rune {
	if e.ExecResult != nil {
		return e.ExecResult.Uch()
	} else {
		return sd4(string(s(e.value)))
	}
}
func (e *seAndNotAssign) Byte() byte {
	if e.ExecResult != nil {
		return e.ExecResult.Byte()
	} else {
		return suu(string(s(e.value)))
	}
}

func (e *seAndNotAssign) IsVerb() bool {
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

func (e *seAndNotAssign) IsLeftOpVerb() bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return len(fo.LParamAcceptm) == 0
	}
	return false
}

func (e *seAndNotAssign) IsRightOpVerb() bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return len(fo.RParamAcceptm) == 0
	}
	return false
}

// e and cen is sequence se;
func (e *seAndNotAssign) ExecResultTypeStr() (str string) {
	fo, bo := seOpFuncsByPrioritym[e.TypeName()]
	if bo {
		return tsa1(fo.ExecResult)
	}
	return ""
}

func (e *seAndNotAssign) LeftAccept(v se) bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		_, lb := fo.LParamAcceptm[v.TypeName()]
		return lb
	}
	return false
}

func (e *seAndNotAssign) RightAccept(v se) bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		//pq("Right Accept",ts(v),v.TypeName())
		_, lb := fo.RParamAcceptm[v.TypeName()]
		return lb
	}
	return false
}

func (e *seAndNotAssign) Priority() int {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return fo.Priority
	}
	return -1
}

func (e *seAndNotAssign) Parent() se {
	//pq("e.bottomLeft",e.bottomLeft, "e.bottomRight", e.bottomRight, "e.String()", e.String(), "e.TypeName()", e.TypeName())
	if e.bottomLeft != nil {
		return e.bottomLeft
	} else {
		return e.bottomRight
	}
}

func (e *seAndNotAssign) ResultType() se {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return fo.ExecResult
	}
	return nil
}

func (e *seAndNotAssign) get(name string) se {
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

func (e *seAndNotAssign) set(name string, v se) bool {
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
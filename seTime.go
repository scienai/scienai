package main

import (
	"log"
)

type seTime struct {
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

func (e *seTime) tLeft() se {
	return e.topLeft
}
func (e *seTime) tRight() se {
	return e.topRight
}
func (e *seTime) bLeft() se {
	return e.bottomLeft
}
func (e *seTime) bRight() se {
	return e.bottomRight
}

func (e *seTime) topleft(ei se) {
	e.topLeft = ei
	ei.bright(e)
}
func (e *seTime) topright(ei se) {
	e.topRight = ei
	ei.bleft(e)
}
func (e *seTime) bottomleft(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomLeft = ei
	ei.tright(e)
}
func (e *seTime) bottomright(ei se) {
	if e.bottomLeft != nil {
		ei.bottomleft(e.bottomLeft)
		e.bottomLeft = nil
	}
	e.bottomRight = nil
	e.bottomRight = ei
	ei.tleft(e)
}

func (e *seTime) tleft(ei se) {
	e.topLeft = ei
}
func (e *seTime) tright(ei se) {
	e.topRight = ei
}
func (e *seTime) bleft(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomLeft = ei
}
func (e *seTime) bright(ei se) {
	e.bottomLeft = nil
	e.bottomRight = nil
	e.bottomRight = ei
}
func (e *seTime) root() (ei se) {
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

func (e *seTime) String() string {
	if e.topLeft != nil && e.topRight != nil {
		return e.topLeft.String() + string(e.value) + e.topRight.String()
	} else if e.topLeft != nil {
		return e.topLeft.String() + string(e.value)
	} else if e.topRight != nil {
		return string(e.value) + e.topRight.String()
	}
	return string(e.value)
}

func (e *seTime) Value() string {
	return string(e.value)
}

func (e *seTime) TypeName() string {
	return "seTime"
}

func (e *seTime) RParamAccept(se) bool {
	return false
}

func (e *seTime) PrintTree(n ...int) {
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

func (e *seTime) Exec() (eo se) {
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

func (e *seTime) Int() int64 {
	if e.ExecResult != nil {
		return e.ExecResult.Int()
	} else {
		return sd(s(e.value))
	}
}
func (e *seTime) Float() float64 {
	if e.ExecResult != nil {
		return e.ExecResult.Float()
	} else {
		return sf(s(e.value))
	}
}

func (e *seTime) Bool() bool {
	if e.ExecResult != nil {
		return e.ExecResult.Bool()
	} else {
		return zb(e.value)
	}
}

func (e *seTime) Str() string {
	if e.ExecResult != nil {
		return e.ExecResult.Str()
	} else {
		return string(s(e.value))
	}
}
func (e *seTime) Uch() rune {
	if e.ExecResult != nil {
		return e.ExecResult.Uch()
	} else {
		return sd4(string(s(e.value)))
	}
}
func (e *seTime) Byte() byte {
	if e.ExecResult != nil {
		return e.ExecResult.Byte()
	} else {
		return suu(string(s(e.value)))
	}
}

func (e *seTime) IsVerb() bool {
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

func (e *seTime) IsLeftOpVerb() bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return len(fo.LParamAcceptm) == 0
	}
	return false
}

func (e *seTime) IsRightOpVerb() bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return len(fo.RParamAcceptm) == 0
	}
	return false
}

// e and cen is sequence se;
func (e *seTime) ExecResultTypeStr() (str string) {
	fo, bo := seOpFuncsByPrioritym[e.TypeName()]
	if bo {
		return tsa1(fo.ExecResult)
	}
	return ""
}

func (e *seTime) LeftAccept(v se) bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		_, lb := fo.LParamAcceptm[v.TypeName()]
		return lb
	}
	return false
}

func (e *seTime) RightAccept(v se) bool {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		//pq("Right Accept",ts(v),v.TypeName())
		_, lb := fo.RParamAcceptm[v.TypeName()]
		return lb
	}
	return false
}

func (e *seTime) Priority() int {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return fo.Priority
	}
	return -1
}

func (e *seTime) Parent() se {
	//pq("e.bottomLeft",e.bottomLeft, "e.bottomRight", e.bottomRight, "e.String()", e.String(), "e.TypeName()", e.TypeName())
	if e.bottomLeft != nil {
		return e.bottomLeft
	} else {
		return e.bottomRight
	}
}

func (e *seTime) ResultType() se {
	fo, bo := seOpFuncsByPrioritym[s(e.value)]
	if bo {
		return fo.ExecResult
	}
	return nil
}

func (e *seTime) get(name string) se {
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

func (e *seTime) set(name string, v se) bool {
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
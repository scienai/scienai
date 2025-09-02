package main

// import (
// 	"fmt"
// )

// // 一个源文件就是一组功能
// type OgSrc interface {
// 	OgSr()
// }

// type OgLineTag interface {
// 	OgLit()
// }

// type Scene struct {
// 	kv map[string]any
// }

// func NewScene() (sc *Scene) {
// 	sc = &Scene{}
// 	sc.kv = make(map[string]any)
// 	return sc
// }

// func (sc *Scene) SetNameValue(name string, value any) {
// 	sc.kv[name] = value
// }

// // og start
// type OgLine interface {
// 	Exec(sc *Scene) Expr
// }

// type OgLines struct {
// 	ls []OgLine
// 	sc *Scene
// }

// func NewOgLines() (ls *OgLines) {
// 	ls = &OgLines{}
// 	return ls
// }

// func (ls *OgLines) LineParsed(i int) (b bool) {
// 	return b
// }

// func (ls *OgLines) LineExec(i int) {
// }

// type Name struct {
// }

// type Expr interface {
// 	Exec(sc *Scene) Expr
// 	String() string
// }

// type Ident struct {
// 	value []CodeChar
// }

// func (v *Ident) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Ident) String() (str string) {
// 	return s(v.value)
// }

// func ScanIdent(src []CodeChar, p int) (v *Ident, np int) {
// 	if src[p] == '_' || src[p] >= 'a' && src[p] <= 'z' || src[p] >= 'A' && src[p] <= 'Z' {
// 		for np = p; np < len(src); np += 1 {
// 			if src[p] == '_' || src[p] >= 'a' && src[p] <= 'z' || src[p] >= 'A' && src[p] <= 'Z' || src[p] >= '0' && src[p] <= '9' {
// 				continue
// 			} else {
// 				return &Ident{value: src[p:np]}, np
// 			}
// 		}
// 	}
// 	return nil, p
// }

// type Blank struct {
// 	value []CodeChar
// }

// func (v *Blank) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Blank) String() (str string) {
// 	return s(v.value)
// }

// func ScanBlank(src []CodeChar, p int) (v *Blank, np int) {
// 	if src[p] == ' ' {
// 		for np = p; np < len(src); np += 1 {
// 			if src[p] == ' ' {
// 				continue
// 			} else {
// 				return &Blank{value: src[p:np]}, np
// 			}
// 		}
// 	}
// 	return nil, p
// }

// type Tab struct {
// 	value []CodeChar
// }

// func (v *Tab) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Tab) String() (str string) {
// 	return s(v.value)
// }

// func ScanTab(src []CodeChar, p int) (v *Tab, np int) {
// 	if src[p] == ' ' {
// 		for np = p; np < len(src); np += 1 {
// 			if src[p] == ' ' {
// 				continue
// 			} else {
// 				return &Tab{value: src[p:np]}, np
// 			}
// 		}
// 	}
// 	return nil, p
// }

// type BlankTab struct {
// 	value []CodeChar
// }

// func (v *BlankTab) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *BlankTab) String() (str string) {
// 	return s(v.value)
// }

// func ScanBlankTab(src []CodeChar, p int) (v *Blank, np int) {
// 	if src[p] == ' ' || src[p] == '\t' {
// 		for np = p; np < len(src); np += 1 {
// 			if src[p] == ' ' || src[p] == '\t' {
// 				continue
// 			} else {
// 				return &Blank{value: src[p:np]}, np
// 			}
// 		}
// 	}
// 	return nil, p
// }

// type LineBreak struct {
// 	value []CodeChar
// }

// func (v *LineBreak) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *LineBreak) String() (str string) {
// 	return s(v.value)
// }

// func ScanLineBreak(src []CodeChar, p int) (v *LineBreak, np int) {
// 	if src[p] == '\r' || src[p] == '\n' {
// 		for np = p; np < len(src); np += 1 {
// 			if src[p] == '\r' || src[p] == '\n' {
// 				continue
// 			} else {
// 				return &LineBreak{value: src[p:np]}, np
// 			}
// 		}
// 	}
// 	return nil, p
// }

// type Space struct {
// 	value []CodeChar
// }

// func (v *Space) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Space) String() (str string) {
// 	return s(v.value)
// }

// func ScanSpace(src []CodeChar, p int) (v *Space, np int) {
// 	if src[p] == ' ' || src[p] == '\t' || src[p] == '\t' || src[p] == '\n' {
// 		for np = p; np < len(src); np += 1 {
// 			if src[p] == ' ' || src[p] == '\t' || src[p] == '\t' || src[p] == '\n' {
// 				continue
// 			} else {
// 				return &Space{value: src[p:np]}, np
// 			}
// 		}
// 	}
// 	return nil, p
// }

// type Int struct {
// 	value []CodeChar
// }

// func (v *Int) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Int) String() (str string) {
// 	return s(v.value)
// }

// func ScanInteger(src []CodeChar, p int) (v *Int, np int) {
// 	if src[p] >= '0' && src[p] <= '9' {
// 		for np = p; np < len(src); np += 1 {
// 			if src[p] >= '0' && src[p] <= '9' {
// 				continue
// 			} else {
// 				return &Int{value: src[p:np]}, np
// 			}
// 		}
// 	}
// 	return nil, p
// }

// // 2.343**343;45.4554354*10**100;
// type Float struct {
// 	value []CodeChar
// }

// func (v *Float) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Float) String() (str string) {
// 	return s(v.value)
// }

// func ScanFloat(src []CodeChar, p int) (v Expr, np int) {
// 	if src[p] >= '0' && src[p] <= '9' {
// 		bdot := false
// 		for np = p; np < len(src); np += 1 {
// 			if src[p] >= '0' && src[p] <= '9' {
// 				continue
// 			} else if p+1 < len(src) && src[p] == '.' && src[p+1] >= '0' && src[p+1] <= '9' && bdot == false {
// 				bdot = true
// 			} else {
// 				if bdot {
// 					return &Float{value: src[p:np]}, np
// 				} else {
// 					return &Int{value: src[p:np]}, np
// 				}
// 			}
// 		}
// 	}
// 	return nil, p
// }

// type String struct {
// 	value []CodeChar
// }

// func (v *String) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *String) String() (str string) {
// 	return s(v.value)
// }

// func ScanString(src []CodeChar, p int) (v *String, np int) {
// 	if src[p] == '"' {
// 		for np = p + 1; np < len(src); np += 1 {
// 			switch src[p] {
// 			case '"':
// 				return &String{value: src[p:np]}, np
// 			case '\\':
// 				np += 1
// 				switch src[p] {
// 				case '"':
// 					np += 1
// 				case '\t':
// 					np += 1
// 				case '\r':
// 					np += 1
// 				case '\n':
// 					np += 1
// 				default:
// 					return nil, np
// 				}
// 			default:
// 				continue
// 			}
// 		}
// 	}
// 	return nil, p
// }

// type Paren struct {
// 	value []Expr
// }

// func (v *Paren) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Paren) String() (str string) {
// 	bs := []byte{}
// 	bs = append(bs, '(')
// 	for i, b := range v.value {
// 		if i > 0 {
// 			bs = append(bs, ',')
// 		}
// 		bs = append(bs, z(b.String())...)
// 	}
// 	bs = append(bs, ')')
// 	return s(bs)
// }

// type LParen struct {
// 	value []CodeChar
// }

// func (v *LParen) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *LParen) String() (str string) {
// 	return s(v.value)
// }

// type RParen struct {
// 	value []CodeChar
// }

// func (v *RParen) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *RParen) String() (str string) {
// 	return s(v.value)
// }

// type Brack struct {
// 	value []Expr
// }

// func (v *Brack) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Brack) String() (str string) {
// 	bs := []byte{}
// 	bs = append(bs, '[')
// 	for i, b := range v.value {
// 		if i > 0 {
// 			bs = append(bs, ',')
// 		}
// 		bs = append(bs, z(b.String())...)
// 	}
// 	bs = append(bs, ']')
// 	return s(bs)
// }

// type LBrack struct {
// 	value []CodeChar
// }

// func (v *LBrack) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *LBrack) String() (str string) {
// 	return s(v.value)
// }

// type RBrack struct {
// 	value []CodeChar
// }

// func (v *RBrack) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *RBrack) String() (str string) {
// 	return s(v.value)
// }

// type Brace struct {
// 	value []Expr
// }

// func (v *Brace) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Brace) String() (str string) {
// 	bs := []byte{}
// 	bs = append(bs, '{')
// 	for i, b := range v.value {
// 		if i > 0 {
// 			bs = append(bs, ',')
// 		}
// 		bs = append(bs, z(b.String())...)
// 	}
// 	bs = append(bs, '}')
// 	return s(bs)
// }

// type LBrace struct {
// 	value []CodeChar
// }

// func (v *LBrace) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *LBrace) String() (str string) {
// 	return s(v.value)
// }

// type RBrace struct {
// 	value []CodeChar
// }

// func (v *RBrace) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *RBrace) String() (str string) {
// 	return s(v.value)
// }

// type AddEqual struct {
// 	value []CodeChar
// }

// func (v *AddEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *AddEqual) String() (str string) {
// 	return s(v.value)
// }

// type AddAdd struct {
// 	value []CodeChar
// }

// func (v *AddAdd) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *AddAdd) String() (str string) {
// 	return s(v.value)
// }

// type Add struct {
// 	value []CodeChar
// }

// func (v *Add) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Add) String() (str string) {
// 	return s(v.value)
// }

// type SubEqual struct {
// 	value []CodeChar
// }

// func (v *SubEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *SubEqual) String() (str string) {
// 	return s(v.value)
// }

// type SubSub struct {
// 	value []CodeChar
// }

// func (v *SubSub) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *SubSub) String() (str string) {
// 	return s(v.value)
// }

// type Sub struct {
// 	value []CodeChar
// }

// func (v *Sub) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Sub) String() (str string) {
// 	return s(v.value)
// }

// type MulEqual struct {
// 	value []CodeChar
// }

// func (v *MulEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *MulEqual) String() (str string) {
// 	return s(v.value)
// }

// type MulMul struct {
// 	value []CodeChar
// }

// func (v *MulMul) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *MulMul) String() (str string) {
// 	return s(v.value)
// }

// type Mul struct {
// 	value []CodeChar
// }

// func (v *Mul) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Mul) String() (str string) {
// 	return s(v.value)
// }

// type QuoEqual struct {
// 	value []CodeChar
// }

// func (v *QuoEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *QuoEqual) String() (str string) {
// 	return s(v.value)
// }

// type QuoQuo struct {
// 	value []CodeChar
// }

// func (v *QuoQuo) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *QuoQuo) String() (str string) {
// 	return s(v.value)
// }

// type Quo struct {
// 	value []CodeChar
// }

// func (v *Quo) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Quo) String() (str string) {
// 	return s(v.value)
// }

// type ModEqual struct {
// 	value []CodeChar
// }

// func (v *ModEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *ModEqual) String() (str string) {
// 	return s(v.value)
// }

// type Mod struct {
// 	value []CodeChar
// }

// func (v *Mod) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Mod) String() (str string) {
// 	return s(v.value)
// }

// type AndEqual struct {
// 	value []CodeChar
// }

// func (v *AndEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *AndEqual) String() (str string) {
// 	return s(v.value)
// }

// type AndAnd struct {
// 	value []CodeChar
// }

// func (v *AndAnd) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *AndAnd) String() (str string) {
// 	return s(v.value)
// }

// type AndBitNot struct {
// 	value []CodeChar
// }

// func (v *AndBitNot) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *AndBitNot) String() (str string) {
// 	return s(v.value)
// }

// type AndBitNotEqual struct {
// 	value []CodeChar
// }

// func (v *AndBitNotEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *AndBitNotEqual) String() (str string) {
// 	return s(v.value)
// }

// type And struct {
// 	value []CodeChar
// }

// func (v *And) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *And) String() (str string) {
// 	return s(v.value)
// }

// type OrEqual struct {
// 	value []CodeChar
// }

// func (v *OrEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *OrEqual) String() (str string) {
// 	return s(v.value)
// }

// type OrOr struct {
// 	value []CodeChar
// }

// func (v *OrOr) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *OrOr) String() (str string) {
// 	return s(v.value)
// }

// type Or struct {
// 	value []CodeChar
// }

// func (v *Or) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Or) String() (str string) {
// 	return s(v.value)
// }

// type BitNotEqual struct {
// 	value []CodeChar
// }

// func (v *BitNotEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *BitNotEqual) String() (str string) {
// 	return s(v.value)
// }

// type BitNot struct {
// 	value []CodeChar
// }

// func (v *BitNot) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *BitNot) String() (str string) {
// 	return s(v.value)
// }

// type LessEqual struct {
// 	value []CodeChar
// }

// func (v *LessEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *LessEqual) String() (str string) {
// 	return s(v.value)
// }

// type LShift struct {
// 	value []CodeChar
// }

// func (v *LShift) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *LShift) String() (str string) {
// 	return s(v.value)
// }

// type LShiftEqual struct {
// 	value []CodeChar
// }

// func (v *LShiftEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *LShiftEqual) String() (str string) {
// 	return s(v.value)
// }

// type Less struct {
// 	value []CodeChar
// }

// func (v *Less) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Less) String() (str string) {
// 	return s(v.value)
// }

// type GreatEqual struct {
// 	value []CodeChar
// }

// func (v *GreatEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *GreatEqual) String() (str string) {
// 	return s(v.value)
// }

// type RShift struct {
// 	value []CodeChar
// }

// func (v *RShift) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *RShift) String() (str string) {
// 	return s(v.value)
// }

// type RShiftEqual struct {
// 	value []CodeChar
// }

// func (v *RShiftEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *RShiftEqual) String() (str string) {
// 	return s(v.value)
// }

// type Great struct {
// 	value []CodeChar
// }

// func (v *Great) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Great) String() (str string) {
// 	return s(v.value)
// }

// type EqualEqual struct {
// 	value []CodeChar
// }

// func (v *EqualEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *EqualEqual) String() (str string) {
// 	return s(v.value)
// }

// type Equal struct {
// 	value []CodeChar
// }

// func (v *Equal) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Equal) String() (str string) {
// 	return s(v.value)
// }

// type NotEqual struct {
// 	value []CodeChar
// }

// func (v *NotEqual) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *NotEqual) String() (str string) {
// 	return s(v.value)
// }

// type Not struct {
// 	value []CodeChar
// }

// func (v *Not) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Not) String() (str string) {
// 	return s(v.value)
// }

// type NewAssign struct {
// 	value []CodeChar
// }

// func (v *NewAssign) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *NewAssign) String() (str string) {
// 	return s(v.value)
// }

// type Colon struct {
// 	value []CodeChar
// }

// func (v *Colon) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Colon) String() (str string) {
// 	return s(v.value)
// }

// type DotDot struct {
// 	value []CodeChar
// }

// func (v *DotDot) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *DotDot) String() (str string) {
// 	return s(v.value)
// }

// type DotDotDot struct {
// 	value []CodeChar
// }

// func (v *DotDotDot) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *DotDotDot) String() (str string) {
// 	return s(v.value)
// }

// type Dot struct {
// 	value []CodeChar
// }

// func (v *Dot) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Dot) String() (str string) {
// 	return s(v.value)
// }

// type Comma struct {
// 	value []CodeChar
// }

// func (v *Comma) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Comma) String() (str string) {
// 	return s(v.value)
// }

// type Semicolon struct {
// 	value []CodeChar
// }

// func (v *Semicolon) Exec(sc *Scene) (expr Expr) {
// 	return v
// }

// func (v *Semicolon) String() (str string) {
// 	return s(v.value)
// }

// func ScanExprNext(src []CodeChar, p int) (v Expr, np int) {
// 	switch src[p] {
// 	case '(':
// 		p += 1
// 		_, p = ScanSpace(src, p)
// 		var itemls []Expr
// 		for {
// 			pi, np := ScanExprNext(src, p)
// 			switch pi.(type) {
// 			case *RParen:
// 				return &Paren{value: itemls}, np
// 			case *Comma:
// 				p = np
// 			default:
// 				itemls = append(itemls, pi)
// 				p = np
// 			}
// 			_, p = ScanSpace(src, p)
// 		}
// 	case ')':
// 		return &RParen{value: src[p : p+1]}, p + 1
// 	case '[':
// 		p += 1
// 		_, p = ScanSpace(src, p)
// 		var itemls []Expr
// 		for {
// 			pi, np := ScanExprNext(src, p)
// 			switch pi.(type) {
// 			case *RParen:
// 				return &Brack{value: itemls}, np
// 			case *Comma:
// 				p = np
// 			default:
// 				itemls = append(itemls, pi)
// 				p = np
// 			}
// 			_, p = ScanSpace(src, p)
// 		}
// 	case ']':
// 		return &RBrack{value: src[p : p+1]}, p + 1
// 	case '{':
// 		p += 1
// 		_, p = ScanSpace(src, p)
// 		var itemls []Expr
// 		for {
// 			pi, np := ScanExprNext(src, p)
// 			switch pi.(type) {
// 			case *RParen:
// 				return &Brace{value: itemls}, np
// 			case *Comma:
// 				p = np

// 			default:
// 				itemls = append(itemls, pi)
// 				p = np
// 			}
// 			_, p = ScanSpace(src, p)
// 		}
// 	case '}':
// 		return &RBrace{value: src[p : p+1]}, p + 1
// 	case '"':
// 		return ScanString(src, p)
// 	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
// 		return ScanFloat(src, p)
// 	case '+':
// 		if src[p+1] == '=' {
// 			return &AddEqual{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '+' {
// 			return &AddAdd{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Add{value: src[p : p+1]}, p + 1
// 		}
// 	case '-':
// 		if src[p+1] == '=' {
// 			return &SubEqual{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '+' {
// 			return &SubSub{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Sub{value: src[p : p+1]}, p + 1
// 		}
// 	case '*':
// 		if src[p+1] == '=' {
// 			return &MulEqual{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '*' {
// 			return &MulMul{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Mul{value: src[p : p+1]}, p + 1
// 		}
// 	case '/':
// 		if src[p+1] == '=' {
// 			return &QuoEqual{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '/' {
// 			return &QuoQuo{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Quo{value: src[p : p+1]}, p + 1
// 		}
// 	case '%':
// 		if src[p+1] == '=' {
// 			return &ModEqual{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Mod{value: src[p : p+1]}, p + 1
// 		}
// 	case '&':
// 		if src[p+1] == '=' {
// 			return &AndEqual{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '&' {
// 			return &AndAnd{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '^' {
// 			return &AndBitNot{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '^' && src[p+2] == '=' {
// 			return &AndBitNotEqual{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &And{value: src[p : p+1]}, p + 1
// 		}
// 	case '|':
// 		if src[p+1] == '=' {
// 			return &OrEqual{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '|' {
// 			return &OrOr{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Or{value: src[p : p+1]}, p + 1
// 		}
// 	case '^':
// 		if src[p+1] == '=' {
// 			return &BitNotEqual{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &BitNot{value: src[p : p+1]}, p + 1
// 		}
// 	case '<':
// 		if src[p+1] == '=' {
// 			return &LessEqual{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '<' {
// 			return &LShift{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '<' && src[p+2] == '=' {
// 			return &LShiftEqual{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Less{value: src[p : p+1]}, p + 1
// 		}
// 	case '>':
// 		if src[p+1] == '=' {
// 			return &GreatEqual{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '<' {
// 			return &RShift{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '<' && src[p+2] == '=' {
// 			return &RShiftEqual{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Great{value: src[p : p+1]}, p + 1
// 		}
// 	case '=':
// 		if src[p+1] == '=' {
// 			return &EqualEqual{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Equal{value: src[p : p+1]}, p + 1
// 		}
// 	case '!':
// 		if src[p+1] == '=' {
// 			return &NotEqual{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Not{value: src[p : p+1]}, p + 1
// 		}
// 	case ':':
// 		if src[p+1] == '=' {
// 			return &NewAssign{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Colon{value: src[p : p+1]}, p + 1
// 		}
// 	case '.':
// 		if src[p+1] == '.' {
// 			return &DotDot{value: src[p : p+2]}, p + 2
// 		} else if src[p+1] == '.' && src[p+2] == '.' {
// 			return &DotDotDot{value: src[p : p+2]}, p + 2
// 		} else {
// 			return &Dot{value: src[p : p+1]}, p + 1
// 		}
// 	case ',':
// 		return &Comma{value: src[p : p+1]}, p + 1
// 	case ';':
// 		return &Semicolon{value: src[p : p+1]}, p + 1
// 	case '\n':
// 		for np := p; np < len(src); np += 1 {
// 			if src[np] == '\n' {
// 				continue
// 			} else {
// 				return &LineBreak{value: src[p:np]}, np
// 			}
// 		}
// 		E("parse error at", p)
// 	//case '?':
// 	//case '#':
// 	//case '@':
// 	//case '$':
// 	//case '~':
// 	//case '_':
// 	//case '`':
// 	default:
// 	}
// 	return nil, p
// }

// func ScanExpr(src []CodeChar, p int) (expr Expr) {
// 	return expr
// }

// type VarLine struct {
// 	name string
// 	expr Expr
// }

// func (vl *VarLine) Exec(sc *Scene) (expr Expr) {
// 	val := expr.Exec(sc)
// 	sc.SetNameValue(vl.name, val)
// 	return val
// }

// //format:var name int|float|string|byte;var name=9438543785|"dsfdksf";var name=func()(){};
// func parseVarLine(src []CodeChar, p int) (varl *VarLine) {
// 	varid, np := ScanIdent(src, p)
// 	if varid == nil || s(varid.value) != "var" {
// 		E("parse error at", p)
// 	}
// 	p = np
// 	var bk *Blank
// 	bk, np = ScanBlank(src, p)
// 	if bk == nil {
// 		E("parse error at", p)
// 	}
// 	p = np
// 	var varna *Ident
// 	varna, np = ScanIdent(src, p)
// 	if varna == nil {
// 		E("parse error at", p)
// 	}
// 	p = np
// 	varl = &VarLine{}
// 	varl.name = s(varna.value)
// 	bk, np = ScanBlank(src, p)
// 	if bk == nil {
// 		if src[p] == '=' {
// 			ScanExpr(src, p)
// 		} else {
// 			E("parse error at", p)
// 		}
// 	} else {
// 		p = np

// 	}

// 	return varse
// }

// type FuncExecLine struct {
// 	expr Expr
// }

// func (vl *FuncExecLine) Exec(sc *Scene) (expr Expr) {
// 	val := expr.Exec(sc)
// 	return val
// }

// //format:var name int|float|string|byte;var name=9438543785|"dsfdksf";var name=func()(){};
// func parseFuncExecLine(src []CodeChar, p int) (varse *VarLine) {

// 	return varse
// }

// func OgRun(src any, params ...any) (er error) {
// 	var ccs []CodeChar
// 	switch src.(type) {
// 	case []byte:
// 		ccs = src.([]byte)
// 	case string:
// 		ccs = []byte(src.(string))
// 	default:
// 		E("源码数据类型错误")
// 	}
// 	cls, clse := code2lines(ccs)
// 	if clse != nil {
// 		return clse
// 	}
// 	for _, cl := range cls {
// 		pq(s(cl))
// 	}
// 	ls := NewOgLines()
// 	sc := NewScene()
// 	for i, li := range cls {
// 		if ls.LineParsed(i) {
// 			ls.LineExec(i)
// 		} else {
// 			fw := codeFirstWord(li, 0)
// 			switch fw {
// 			case "rule":

// 			case "func":

// 			case "if":

// 			case "for":

// 			case "switch":
// 			case "var":
// 				vl := parseVarLine(li, 0)
// 				ls.ls = append(ls.ls, vl)
// 				vl.Exec(sc)
// 			case "go":

// 			case "emit":

// 			case "slot":

// 			default:
// 				//函数调用行
// 				fe := parseFuncExecLine(li, 0)
// 				ls.ls = append(ls.ls, fe)
// 				fe.Exec(sc)
// 			}
// 		}
// 	}
// 	fmt.P(er)
// 	return er
// }

// func OgAiRun(srcdb any, params ...any) (er error) {

// 	for true {
// 		inputlis:=csml()
// 		OgParse(inputlis, ogai)
// 	}
// }

// func OgAiSleep(srcdb any, params ...any) (er error) {
// 	for true {
// 		inputlis:=csml()
// 		OgParse(inputlis, ogai)
// 	}
// }

// func OgAiWakeUp(srcdb any, params ...any) (er error) {

// 	for true {
// 		inputlis:=csml()
// 		OgParse(inputlis, ogai)
// 	}
// }

// type Def struct {

// }

// type OgValue struct {
// 	value []CodeChar
// 	parent []CodeChar
// 	items  []OgValue
// }

// type OgSenele struct {
// 	name string
// 	left Def
// 	right Def
// 	verb string
// 	fu	 func(...any) (any)
// 	left_value Def
// 	right_value Def
// 	value any
// }

// func Match(src []CodeChar,p int, tr *OgVerbTree) (co CodeObject, np int) {

// 	for i, ru:=range varlinerules {
// 		ph,np:=ScanPh(src,p)
// 		if ph.Is(ph) {

// 		}
// 	}
// }

// func MatchExec(src []CodeChar,p int) (co CodeObject, np int) {

// }

// func Exec(co CodeObject) {

// }

// type OgSenele struct {
// 	name string
// 	left Def
// 	right Def
// 	verb string
// 	fu	 func(...any) (any)
// 	left_value Def
// 	right_value Def
// 	value any
// 	ele   []OgSenele
// }

// var OgOpPriorityM map[string]int
// var OgOpLeftRightM map[string]int
// var OgOpLeftM map[string]int
// var OgOpRightM map[string]int

// func OgAiStart(code []CodeChar, params ...any) (er error) {
// 	lis,_:=code2lines(code)
// 	for i,li:=range lis {
// 		phs:=codeLineSplit(li)
// 		//初步打标

// 		for _,ph:=range phs {

// 		}
// 		//建立词树
// 		for true {
// 			//括概括话

// 			//操作概括话
// 			//得到词语树
// 		}
// 		for _,ph:=range phs {
// 			if ph==
// 			OgOpPriorityM[ph]
// 			if verbm[ph] {

// 			}
// 		}
// 	}

// 	for true {
// 		inputlis:=csml()
// 		OgParse(inputlis, ogai)
// 	}
// }

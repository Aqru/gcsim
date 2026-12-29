package eval

import "github.com/genshinsim/gcsim/pkg/gcs/ast"

// newNumber returns a pointer to a copy of n. Scripts make thousands of numbers per iteration and never change
// one, so they come from chunks instead of one allocation each.
func (e *Eval) newNumber(n number) *number {
	if len(e.numbers) == 0 {
		e.numbers = make([]number, 64)
	}
	p := &e.numbers[0]
	e.numbers = e.numbers[1:]
	*p = n
	return p
}

// numberOp is constant.BinaryOp for two numbers without the conversions. It reports false for what it leaves to
// BinaryOp: division by an integer zero and unknown operators.
func numberOp(op ast.TokenType, l, r *number) (number, bool) {
	isFloat := l.isFloat || r.isFloat
	switch op {
	case ast.ItemPlus:
		if isFloat {
			return number{fval: ntof(l) + ntof(r), isFloat: true}, true
		}
		return number{ival: l.ival + r.ival}, true
	case ast.ItemMinus:
		if isFloat {
			return number{fval: ntof(l) - ntof(r), isFloat: true}, true
		}
		return number{ival: l.ival - r.ival}, true
	case ast.ItemAsterisk:
		if isFloat {
			return number{fval: ntof(l) * ntof(r), isFloat: true}, true
		}
		return number{ival: l.ival * r.ival}, true
	case ast.ItemForwardSlash:
		if isFloat {
			if !r.isFloat && r.ival == 0 {
				return number{}, false
			}
			return number{fval: ntof(l) / ntof(r), isFloat: true}, true
		}
		if r.ival == 0 {
			return number{}, false
		}
		return number{ival: l.ival / r.ival}, true
	case ast.OpGreaterThan:
		return truth(ntof(l) > ntof(r)), true
	case ast.OpGreaterThanOrEqual:
		return truth(ntof(l) >= ntof(r)), true
	case ast.OpEqual:
		return truth(ntof(l) == ntof(r)), true
	case ast.OpNotEqual:
		return truth(ntof(l) != ntof(r)), true
	case ast.OpLessThan:
		return truth(ntof(l) < ntof(r)), true
	case ast.OpLessThanOrEqual:
		return truth(ntof(l) <= ntof(r)), true
	case ast.LogicAnd:
		return truth(ntob(l) && ntob(r)), true
	case ast.LogicOr:
		return truth(ntob(l) || ntob(r)), true
	}
	return number{}, false
}

func truth(b bool) number {
	if b {
		return number{ival: 1}
	}
	return number{}
}

func otob(v Obj) bool {
	switch x := v.(type) {
	case *number:
		return ntob(x)
	case *strval:
		return true
	default:
		return false
	}
}

func ntob(v *number) bool {
	// check int 0
	if !v.isFloat && v.ival == 0 {
		return false
	}
	// check float 0
	if v.isFloat && v.fval == 0 {
		return false
	}
	// otherwise true
	return true
}

func bton(b bool) *number {
	if b {
		return &number{ival: 1, fval: 1}
	}
	return &number{}
}

func ntof(v *number) float64 {
	if v.isFloat {
		return v.fval
	}
	return float64(v.ival)
}

func ntoi(v *number) int64 {
	if v.isFloat {
		return int64(v.fval)
	}
	return v.ival
}

func eq(l, r *number) *number {
	return bton(ntof(l) == ntof(r))
}

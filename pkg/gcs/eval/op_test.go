package eval

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/constant"
)

// The shortcut must answer exactly like the general path for every operator and mix of types.
func TestNumberOpMatchesConstant(t *testing.T) {
	ops := []ast.TokenType{
		ast.ItemPlus, ast.ItemMinus, ast.ItemAsterisk, ast.ItemForwardSlash, ast.OpGreaterThan,
		ast.OpGreaterThanOrEqual, ast.OpEqual, ast.OpNotEqual, ast.OpLessThan, ast.OpLessThanOrEqual,
		ast.LogicAnd, ast.LogicOr, ast.LogicNot,
	}
	vals := []*number{
		{},
		{ival: 1},
		{ival: -7},
		{ival: math.MaxInt64},
		bton(true),
		{isFloat: true},
		{isFloat: true, fval: 0.1},
		{isFloat: true, fval: -3},
		{isFloat: true, fval: math.NaN()},
		{isFloat: true, fval: math.Inf(1)},
	}
	for _, op := range ops {
		for _, l := range vals {
			for _, r := range vals {
				got, ok := numberOp(op, l, r)
				res, err := constant.BinaryOp(ast.Token{Typ: op}, makeConstant(l), makeConstant(r))
				if ok != (err == nil) {
					t.Fatalf("%v %v %v: shortcut %v, error %v", l.Inspect(), op, r.Inspect(), ok, err)
				}
				if !ok {
					continue
				}
				want := fromConstant(res).(*number)
				if got.isFloat != want.isFloat || got.ival != want.ival ||
					math.Float64bits(got.fval) != math.Float64bits(want.fval) {
					t.Fatalf("%v %v %v: got %+v, want %+v", l.Inspect(), op, r.Inspect(), got, *want)
				}
			}
		}
	}
}

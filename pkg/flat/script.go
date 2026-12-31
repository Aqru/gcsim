package flat

import (
	"errors"
	"strings"

	"github.com/genshinsim/gcsim/pkg/conditional"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/shortcut"
)

// The script becomes closures once per team: variables are slots of Sim.vars and a number never
// goes to the heap. A function is compiled anew at every call, so its variables are slots too;
// recursion, functions as values and strings refuse the team.

type (
	number struct {
		ival    int64
		fval    float64
		isFloat bool
	}
	numFn  func(*Sim) number
	stmtFn func(*Sim) flow
	flow   uint8

	scope struct {
		parent *scope
		slots  map[string]int
		fns    map[string]*ast.FuncLit
		// known are the names whose value is the same whenever this scope runs: a number, a map or
		// execute_action of gcsim under another name
		known map[string]ast.Expr
	}
	compiler struct {
		s     *Sim
		slots int
		depth int  // functions being compiled
		calls int  // functions compiled
		loose bool // break and continue have nothing to act on but the function
		acts  bool // something compiled so far takes time
	}
)

const (
	flowNext flow = iota
	flowBreak
	flowContinue
	flowFall
	flowReturn
	flowStop // the fight is over
)

func (s *Sim) compile(n ast.Node) {
	b, ok := n.(*ast.BlockStmt)
	if !ok {
		Refuse("script")
	}
	c := &compiler{s: s}
	s.script = c.block(b, nil)
	s.vars = make([]number, c.slots)
}

func (s *scope) find(name string) (int, bool) {
	for ; s != nil; s = s.parent {
		if i, ok := s.slots[name]; ok {
			return i, true
		}
		if s.fns[name] != nil || s.known[name] != nil {
			return 0, false
		}
	}
	return 0, false
}

func (s *scope) constant(name string) ast.Expr {
	for ; s != nil; s = s.parent {
		if x := s.known[name]; x != nil {
			return x
		}
		if _, ok := s.slots[name]; ok || s.fns[name] != nil {
			return nil
		}
	}
	return nil
}

func (s *scope) has(name string) bool {
	_, ok := s.slots[name]
	return ok || s.fns[name] != nil || s.known[name] != nil
}

// function finds the function of the name and the scope it was made in.
func (s *scope) function(name string) (*ast.FuncLit, *scope) {
	for ; s != nil; s = s.parent {
		if f := s.fns[name]; f != nil {
			return f, s
		}
		if _, ok := s.slots[name]; ok || s.known[name] != nil {
			return nil, nil
		}
	}
	return nil, nil
}

func newScope(parent *scope) *scope { return &scope{parent: parent, slots: map[string]int{}} }

func (c *compiler) declare(name string, sc *scope) int {
	if sc.has(name) {
		Refuse("script: %v twice", name)
	}
	i := c.slots
	c.slots++
	sc.slots[name] = i
	return i
}

func (c *compiler) block(b *ast.BlockStmt, parent *scope) stmtFn {
	sc := newScope(parent)
	list := make([]stmtFn, 0, len(b.List))
	for _, n := range b.List {
		list = append(list, c.node(n, sc))
	}
	if len(list) == 1 {
		return list[0]
	}
	return func(s *Sim) flow {
		for _, f := range list {
			if r := f(s); r != flowNext {
				return r
			}
		}
		return flowNext
	}
}

func (c *compiler) node(n ast.Node, sc *scope) stmtFn {
	switch v := n.(type) {
	case *ast.BlockStmt:
		return c.block(v, sc)
	case *ast.LetStmt:
		if x := c.builtin(v.Val, sc); x != nil {
			c.know(v.Ident.Val, x, sc)
			return func(*Sim) flow { return flowNext }
		}
		val := c.num(v.Val, sc)
		i := c.declare(v.Ident.Val, sc)
		return func(s *Sim) flow { s.vars[i] = val(s); return flowNext }
	case *ast.AssignStmt:
		val := c.num(v.Val, sc)
		i, ok := sc.find(v.Ident.Val)
		if !ok {
			Refuse("script: %v", v.Ident.Val)
		}
		return func(s *Sim) flow { s.vars[i] = val(s); return flowNext }
	case *ast.FnStmt:
		if sc.has(v.Ident.Val) {
			Refuse("script: %v twice", v.Ident.Val)
		}
		if sc.fns == nil {
			sc.fns = map[string]*ast.FuncLit{}
		}
		sc.fns[v.Ident.Val] = v.Func
		return func(*Sim) flow { return flowNext }
	case *ast.ReturnStmt:
		if x, ok := v.Val.(*ast.CallExpr); ok && c.builtin(x.Fun, sc) != nil {
			run := c.execute(x, sc)
			return func(s *Sim) flow {
				if r := run(s); r != flowNext {
					return r
				}
				s.ret = number{}
				return flowReturn
			}
		}
		val := c.num(v.Val, sc)
		return func(s *Sim) flow { s.ret = val(s); return flowReturn }
	case *ast.ForStmt:
		return c.loop(v, sc)
	case *ast.SwitchStmt:
		return c.choice(v, sc)
	case *ast.CtrlStmt:
		if c.loose {
			Refuse("script: %v outside a loop", v.Typ)
		}
		switch v.Typ {
		case ast.CtrlFallthrough:
			return func(*Sim) flow { return flowFall }
		case ast.CtrlBreak:
			return func(*Sim) flow { return flowBreak }
		case ast.CtrlContinue:
			return func(*Sim) flow { return flowContinue }
		}
	case *ast.IfStmt:
		no := stmtFn(func(*Sim) flow { return flowNext })
		if x, ok := c.sure(v.Condition, sc); ok { // what never runs need not be known
			if x.bool() {
				return c.block(v.IfBlock, sc)
			}
			if v.ElseBlock != nil {
				return c.node(v.ElseBlock, sc)
			}
			return no
		}
		cond := c.cond(v.Condition, sc)
		yes := c.block(v.IfBlock, sc)
		if v.ElseBlock != nil {
			no = c.node(v.ElseBlock, sc)
		}
		return func(s *Sim) flow {
			if cond(s) {
				return yes(s)
			}
			return no(s)
		}
	case *ast.WhileStmt:
		cond := c.cond(v.Condition, sc)
		body := c.body(v.WhileBlock, sc)
		return func(s *Sim) flow { // as in gcsim, a return only ends the round
			for cond(s) {
				switch body(s) {
				case flowBreak:
					return flowNext
				case flowStop:
					return flowStop
				}
			}
			return flowNext
		}
	case *ast.CallExpr:
		return c.call(v, sc)
	}
	if _, ok := n.(*ast.NumberLit); ok {
		return func(*Sim) flow { return flowNext }
	}
	Refuse("script: %T", n)
	return nil
}

// body is a block in which break and continue mean something.
func (c *compiler) body(b *ast.BlockStmt, sc *scope) stmtFn {
	was := c.loose
	c.loose = false
	f := c.block(b, sc)
	c.loose = was
	return f
}

func (c *compiler) loop(v *ast.ForStmt, parent *scope) stmtFn {
	sc := newScope(parent)
	next := stmtFn(func(*Sim) flow { return flowNext })
	init, post := next, next
	cond := func(*Sim) bool { return true }
	if v.Init != nil {
		init = c.node(v.Init, sc)
	}
	if v.Cond != nil {
		cond = c.cond(v.Cond, sc)
	}
	body := c.body(v.Body, sc)
	if v.Post != nil {
		post = c.node(v.Post, sc)
	}
	return func(s *Sim) flow {
		if init(s) == flowStop {
			return flowStop
		}
		for cond(s) {
			switch body(s) {
			case flowBreak:
				return flowNext
			case flowStop:
				return flowStop
			}
			if post(s) == flowStop {
				return flowStop
			}
		}
		return flowNext
	}
}

// choice is a switch: gcsim looks at every case until one runs, and goes on to the next ones after
// a continue too.
func (c *compiler) choice(v *ast.SwitchStmt, sc *scope) stmtFn {
	var on numFn
	if v.Condition != nil {
		on = c.num(v.Condition, sc)
	}
	type branch struct {
		is  numFn
		run stmtFn
	}
	var list []branch
	for _, x := range v.Cases {
		list = append(list, branch{c.num(x.Condition, sc), c.body(x.Body, sc)})
	}
	var other stmtFn
	if v.Default != nil {
		other = c.block(v.Default, sc)
	}
	return func(s *Sim) flow {
		var x number
		if on != nil {
			x = on(s)
		}
		found, fall := false, false
		for i := range list {
			is := list[i].is(s)
			if !fall && (on == nil && !is.bool() || on != nil && is.float() != x.float()) {
				continue
			}
			found = true
			switch r := list[i].run(s); r {
			case flowFall:
				fall = true
			case flowContinue:
			case flowBreak:
				return flowNext
			default:
				return r
			}
		}
		if other != nil && (!found || fall) {
			return other(s)
		}
		return flowNext
	}
}

const maxCalls = 3000

// builtin tells execute_action of gcsim, by its own name or by another.
func (c *compiler) builtin(x ast.Expr, sc *scope) ast.Expr {
	id, ok := x.(*ast.Ident)
	if !ok {
		return nil
	}
	if k, ok := sc.constant(id.Value).(*ast.Ident); ok {
		return k
	}
	if _, ok := sc.find(id.Value); ok || id.Value != "execute_action" || sc.constant(id.Value) != nil {
		return nil
	}
	if fn, _ := sc.function(id.Value); fn != nil {
		return nil
	}
	return id
}

func (c *compiler) know(name string, x ast.Expr, sc *scope) {
	if sc.has(name) {
		Refuse("script: %v twice", name)
	}
	if sc.known == nil {
		sc.known = map[string]ast.Expr{}
	}
	sc.known[name] = x
}

// value is an argument that is the same every time: a number or a map of numbers.
func (c *compiler) value(x ast.Expr, sc *scope) ast.Expr {
	switch v := x.(type) {
	case *ast.Ident:
		if k := sc.constant(v.Value); k != nil {
			if _, ok := k.(*ast.Ident); !ok {
				return k
			}
		}
		return nil
	case *ast.MapExpr:
		m := &ast.MapExpr{Fields: map[string]ast.Expr{}}
		for k, f := range v.Fields {
			n, ok := c.sure(f, sc)
			if !ok {
				return nil
			}
			m.Fields[k] = &ast.NumberLit{IntVal: n.ival, FloatVal: n.fval, IsFloat: n.isFloat}
		}
		return m
	}
	if n, ok := c.sure(x, sc); ok {
		return &ast.NumberLit{IntVal: n.ival, FloatVal: n.fval, IsFloat: n.isFloat}
	}
	return nil
}

// sure gives the value of an expression that is the same every time and draws no random numbers.
func (c *compiler) sure(x ast.Expr, sc *scope) (number, bool) {
	switch v := x.(type) {
	case *ast.NumberLit:
		return lit(v), true
	case *ast.Ident:
		if n, ok := sc.constant(v.Value).(*ast.NumberLit); ok {
			return lit(n), true
		}
	case *ast.Field:
		if v.Value[0] == "keys" || v.Value[0] == "action" {
			return c.constant(v.Value)(nil), true
		}
		if c.nobody(v.Value) || len(v.Value) == 1 && v.Value[0] == "airborne" && !c.s.stellarSwirl && !c.s.lifts {
			return number{}, true
		}
	case *ast.UnaryExpr:
		if n, ok := c.sure(v.Right, sc); ok && v.Op.Typ == ast.LogicNot {
			return truth(!n.bool()), true
		}
	case *ast.BinaryExpr:
		l, ok1 := c.sure(v.Left, sc)
		r, ok2 := c.sure(v.Right, sc)
		switch op := v.Op.Typ; op {
		case ast.LogicAnd, ast.LogicOr:
			or := op == ast.LogicOr
			if ok1 && ok2 {
				return truth(or && (l.bool() || r.bool()) || l.bool() && r.bool()), true
			}
			if ok1 && l.bool() == or && pure(v.Right) || ok2 && r.bool() == or && pure(v.Left) {
				return truth(or), true
			}
		case ast.OpEqual:
			return truth(l.float() == r.float()), ok1 && ok2
		case ast.OpNotEqual:
			return truth(l.float() != r.float()), ok1 && ok2
		}
	}
	return number{}, false
}

// nobody tells a status that no code of this team gives.
func (c *compiler) nobody(path []string) bool {
	if len(path) != 3 || path[1] != "status" && path[1] != "mods" {
		return false
	}
	k, ok := shortcut.CharNameToKey[path[0]]
	if !ok {
		return false
	}
	c.s.index(k)
	_, known := c.s.keys[path[2]]
	return !known && c.s.foreign(path[2])
}

// pure tells that nothing happens when the expression is evaluated.
func pure(x ast.Expr) bool {
	switch v := x.(type) {
	case *ast.NumberLit, *ast.Ident, *ast.Field:
		return true
	case *ast.UnaryExpr:
		return pure(v.Right)
	case *ast.BinaryExpr:
		return v.Op.Typ != ast.ItemForwardSlash && pure(v.Left) && pure(v.Right)
	}
	return false
}

// assigns tells whether something in the block changes the variable.
func assigns(n ast.Node, name string) bool {
	switch v := n.(type) {
	case *ast.BlockStmt:
		if v != nil {
			for _, x := range v.List {
				if assigns(x, name) {
					return true
				}
			}
		}
	case *ast.AssignStmt:
		return v.Ident.Val == name
	case *ast.FnStmt:
		return assigns(v.Func.Body, name)
	case *ast.IfStmt:
		return assigns(v.IfBlock, name) || v.ElseBlock != nil && assigns(v.ElseBlock, name)
	case *ast.WhileStmt:
		return assigns(v.WhileBlock, name)
	case *ast.ForStmt:
		return v.Init != nil && assigns(v.Init, name) || v.Post != nil && assigns(v.Post, name) || assigns(v.Body, name)
	case *ast.SwitchStmt:
		for _, x := range v.Cases {
			if assigns(x.Body, name) {
				return true
			}
		}
		return assigns(v.Default, name)
	}
	return false
}

// user compiles a call of a function of the script. With value the result is in Sim.ret.
func (c *compiler) user(v *ast.CallExpr, sc *scope, value bool) stmtFn {
	id, ok := v.Fun.(*ast.Ident)
	if !ok {
		return nil
	}
	fn, home := sc.function(id.Value)
	if fn == nil {
		return nil
	}
	c.calls++
	if c.depth > 10 || c.calls > maxCalls {
		Refuse("script: too many calls")
	}
	if _, ok := fn.Signature.ResultType.(*ast.NumberType); !ok || len(v.Args) != len(fn.Args) || !ends(fn.Body, value) {
		Refuse("script: function %v", id.Value)
	}
	local := newScope(home)
	args := make([]numFn, 0, len(v.Args))
	slot := make([]int, 0, len(v.Args))
	for i, a := range fn.Args {
		if x := c.value(v.Args[i], sc); x != nil && !assigns(fn.Body, a.Value) {
			c.know(a.Value, x, local)
			continue
		}
		args = append(args, c.num(v.Args[i], sc))
		slot = append(slot, c.declare(a.Value, local))
	}
	loose, acts := c.loose, c.acts
	c.loose, c.acts = true, false
	c.depth++
	body := c.block(fn.Body, local)
	c.depth--
	if value && c.acts {
		Refuse("script: function %v takes time", id.Value)
	}
	c.loose, c.acts = loose, acts || c.acts
	return func(s *Sim) flow {
		for i, a := range args {
			s.vars[slot[i]] = a(s)
		}
		s.ret = number{}
		if r := body(s); r == flowStop {
			return r
		}
		return flowNext
	}
}

// ends says whether a function with this body gives something gcsim accepts. Without a return that
// is the value of its last statement; if somebody needs it, it has to be nothing, which counts as 0.
func ends(b *ast.BlockStmt, value bool) bool {
	if b == nil {
		return true
	}
	if len(b.List) == 0 {
		return false
	}
	switch v := b.List[len(b.List)-1].(type) {
	case *ast.IfStmt:
		if !ends(v.IfBlock, value) {
			return false
		}
		switch e := v.ElseBlock.(type) {
		case nil:
			return true
		case *ast.BlockStmt:
			return ends(e, value)
		case *ast.IfStmt:
			return ends(&ast.BlockStmt{List: []ast.Node{e}}, value)
		}
		return false
	case *ast.SwitchStmt:
		for _, x := range v.Cases {
			if !ends(x.Body, value) {
				return false
			}
		}
		return ends(v.Default, value)
	case *ast.BlockStmt:
		return ends(v, value)
	case *ast.AssignStmt, *ast.CallExpr, *ast.NumberLit:
		return !value
	}
	return true
}

func (c *compiler) fun(v *ast.CallExpr, sc *scope) string {
	id, ok := v.Fun.(*ast.Ident)
	if !ok {
		Refuse("script: call")
	}
	if _, ok := sc.find(id.Value); ok {
		Refuse("script: call of a variable")
	}
	if fn, _ := sc.function(id.Value); fn != nil {
		Refuse("script: call of a function")
	}
	return id.Value
}

func (c *compiler) call(v *ast.CallExpr, sc *scope) stmtFn {
	if c.builtin(v.Fun, sc) != nil {
		return c.execute(v, sc)
	}
	if f := c.user(v, sc, false); f != nil {
		return f
	}
	switch name := c.fun(v, sc); name {
	case "wait", "sleep", "delay":
		if len(v.Args) != 1 {
			Refuse("script: %v", name)
		}
		arg := c.num(v.Args[0], sc)
		c.acts = true
		if name == "delay" {
			return func(s *Sim) flow {
				if f := arg(s).int(); f > 0 {
					s.delay += int(f)
				}
				return flowNext
			}
		}
		return func(s *Sim) flow {
			for f := s.F + int(arg(s).int()); s.F < f; {
				if s.step(f - s.F) {
					return flowStop
				}
			}
			return flowNext
		}
	case "print":
		var args []numFn // they may draw random numbers
		for _, a := range v.Args {
			if _, ok := a.(*ast.StringLit); !ok {
				args = append(args, c.num(a, sc))
			}
		}
		return func(s *Sim) flow {
			for _, a := range args {
				a(s)
			}
			return flowNext
		}
	case "pick_up_crystallize":
		if ele, anyEle, ok := c.shards(v); ok {
			return func(s *Sim) flow { s.PickUp(ele, anyEle); return flowNext }
		}
	case "set_starting_verdant_dew":
		if len(v.Args) != 1 {
			Refuse("script: %v", name)
		}
		arg := c.num(v.Args[0], sc)
		return func(s *Sim) flow {
			n := int(arg(s).int())
			if n < 0 || n > player.MaxVerdantDew || s.F > 1 {
				s.Fail(errors.New("starting verdant dew"))
				return flowNext
			}
			s.lunar.dew = n
			return flowNext
		}
	case "set_particle_delay":
		if len(v.Args) != 2 {
			Refuse("script: %v", name)
		}
		who, ok := v.Args[0].(*ast.StringLit)
		if !ok {
			Refuse("script: %v", name)
		}
		k, ok := shortcut.CharNameToKey[strings.Trim(who.Value, "\"")]
		if !ok {
			Refuse("script: %v", name)
		}
		ch := c.s.Chars[c.s.index(k)]
		arg := c.num(v.Args[1], sc)
		Keep(c.s, &ch.ParticleDelay)
		return func(s *Sim) flow { ch.ParticleDelay = int(arg(s).int()); return flowNext }
	default:
		Refuse("script: %v", name)
	}
	return nil
}

// execute compiles an action.
func (c *compiler) execute(v *ast.CallExpr, sc *scope) stmtFn {
	c.acts = true
	if len(v.Args) != 3 {
		Refuse("script: action")
	}
	who, ok1 := c.value(v.Args[0], sc).(*ast.NumberLit)
	act, ok2 := c.value(v.Args[1], sc).(*ast.NumberLit)
	p, ok3 := c.value(v.Args[2], sc).(*ast.MapExpr)
	if !ok1 || !ok2 || !ok3 {
		Refuse("script: action")
	}
	var params Params
	if len(p.Fields) > 0 {
		params = make(Params, len(p.Fields))
	}
	for k, f := range p.Fields {
		n, ok := f.(*ast.NumberLit)
		if !ok {
			Refuse("script: parameter %v", k)
		}
		x := lit(n)
		params[k] = int(x.float())
	}
	char := c.s.index(keys.Char(who.IntVal))
	a := action.Action(act.IntVal)
	if a != action.ActionSwap && (int(a) >= len(stateOf) || c.s.Chars[char].act(a) == nil) {
		Refuse("%v of %v", a, c.s.Chars[char].Base.Key)
	}
	if a == action.ActionWalk {
		for k := range params {
			if k != "f" {
				Refuse("walk with %v", k)
			}
		}
	} else if x := c.s.Chars[char]; c.s.lifts && !x.Flies && (a == action.ActionLowPlunge || a == action.ActionHighPlunge) {
		Refuse("a plunge of %v beside Xianyun", x.Base.Key)
	} else if x.falls && len(params) == 1 && params["collision"] != 0 && (a == action.ActionLowPlunge || a == action.ActionHighPlunge) {
		// every plunge from the air knows it
	} else if f := x.Check; f != nil {
		f(a, params)
	} else if len(params) > 0 {
		Refuse("parameters of %v of %v", a, c.s.Chars[char].Base.Key)
	}
	return func(s *Sim) flow {
		for s.active != char { // a swap to a sealed character may break the seal instead
			if !s.do(char, action.ActionSwap, nil) {
				return flowStop
			}
		}
		if !s.do(char, a, params) {
			return flowStop
		}
		return flowNext
	}
}

// shards reads what a script picks up; the element has to be one gcsim knows.
func (c *compiler) shards(v *ast.CallExpr) (ele attributes.Element, anyEle, ok bool) {
	if len(v.Args) != 1 {
		return ele, false, false
	}
	e, ok := v.Args[0].(*ast.StringLit)
	if !ok {
		return ele, false, false
	}
	name := strings.Trim(e.Value, "\"")
	ele, ok = ast.EleKeys[name]
	return ele, name == "any", ok || name == "any"
}

func (s *Sim) index(k keys.Char) int {
	for i, c := range s.Chars {
		if c.Base.Key == k {
			return i
		}
	}
	Refuse("%v is not on the team", k)
	return 0
}

func lit(v *ast.NumberLit) number {
	return number{ival: v.IntVal, fval: v.FloatVal, isFloat: v.IsFloat}
}

func (n number) float() float64 {
	if n.isFloat {
		return n.fval
	}
	return float64(n.ival)
}

func (n number) int() int64 {
	if n.isFloat {
		return int64(n.fval)
	}
	return n.ival
}

func (n number) bool() bool {
	if n.isFloat {
		return n.fval != 0
	}
	return n.ival != 0
}

func truth(b bool) number {
	if b {
		return number{ival: 1}
	}
	return number{}
}

func (c *compiler) num(ex ast.Expr, sc *scope) numFn {
	switch v := ex.(type) {
	case *ast.NumberLit:
		n := lit(v)
		return func(*Sim) number { return n }
	case *ast.Ident:
		if n, ok := c.sure(v, sc); ok {
			return func(*Sim) number { return n }
		}
		i, ok := sc.find(v.Value)
		if !ok {
			Refuse("script: %v", v.Value)
		}
		return func(s *Sim) number { return s.vars[i] }
	case *ast.Field:
		if n := len(v.Value); n != 3 || v.Value[2] != "ready" || v.Value[1] != "skill" && v.Value[1] != "burst" {
			return c.numField(v.Value)
		}
		f := c.field(v.Value)
		return func(s *Sim) number { return truth(f(s)) }
	case *ast.CallExpr:
		if f := c.user(v, sc, true); f != nil {
			return func(s *Sim) number { f(s); return s.ret }
		}
		switch name := c.fun(v, sc); {
		case name == "is_even" && len(v.Args) == 1:
			x := c.num(v.Args[0], sc)
			return func(s *Sim) number { return truth(x(s).int()%2 == 0) }
		case name == "pick_up_crystallize":
			if ele, anyEle, ok := c.shards(v); ok {
				return func(s *Sim) number { return truth(s.PickUp(ele, anyEle)) }
			}
		}
		if len(v.Args) != 0 {
			Refuse("script: call with arguments")
		}
		switch c.fun(v, sc) {
		case "randnorm":
			return func(s *Sim) number { return number{fval: s.Rand.NormFloat64(), isFloat: true} }
		case "rand":
			return func(s *Sim) number { return number{fval: s.Rand.Float64(), isFloat: true} }
		case "f":
			return func(s *Sim) number { return number{ival: int64(s.F)} }
		}
	case *ast.UnaryExpr:
		r := c.num(v.Right, sc)
		switch v.Op.Typ {
		case ast.LogicNot:
			return func(s *Sim) number { return truth(!r(s).bool()) }
		case ast.ItemMinus:
			return func(s *Sim) number {
				x := r(s)
				if x.isFloat {
					return number{fval: 0 - x.fval, isFloat: true}
				}
				return number{ival: -x.ival}
			}
		}
	case *ast.BinaryExpr:
		return c.binary(v, sc)
	}
	Refuse("script: %T", ex)
	return nil
}

func (c *compiler) binary(v *ast.BinaryExpr, sc *scope) numFn {
	op := v.Op.Typ
	if op == ast.LogicAnd || op == ast.LogicOr {
		f := c.cond(v, sc)
		return func(s *Sim) number { return truth(f(s)) }
	}
	l, r := c.num(v.Left, sc), c.num(v.Right, sc)
	math := func(i func(a, b int64) int64, f func(a, b float64) float64) numFn {
		return func(s *Sim) number {
			a := l(s)
			b := r(s)
			if a.isFloat || b.isFloat {
				return number{fval: f(a.float(), b.float()), isFloat: true}
			}
			return number{ival: i(a.ival, b.ival)}
		}
	}
	cmp := func(f func(a, b float64) bool) numFn {
		return func(s *Sim) number { a := l(s).float(); return truth(f(a, r(s).float())) }
	}
	switch op {
	case ast.ItemPlus:
		return math(func(a, b int64) int64 { return a + b }, func(a, b float64) float64 { return a + b })
	case ast.ItemMinus:
		return math(func(a, b int64) int64 { return a - b }, func(a, b float64) float64 { return a - b })
	case ast.ItemAsterisk:
		return math(func(a, b int64) int64 { return a * b }, func(a, b float64) float64 { return a * b })
	case ast.ItemForwardSlash:
		if d, ok := v.Right.(*ast.NumberLit); ok && lit(d).float() != 0 {
			return math(func(a, b int64) int64 { return a / b }, func(a, b float64) float64 { return a / b })
		}
		return func(s *Sim) number {
			a := l(s)
			b := r(s)
			if !b.isFloat && b.ival == 0 {
				s.Fail(errors.New("division by zero"))
				return number{}
			}
			if a.isFloat || b.isFloat {
				return number{fval: a.float() / b.float(), isFloat: true}
			}
			return number{ival: a.ival / b.ival}
		}
	case ast.OpGreaterThan:
		return cmp(func(a, b float64) bool { return a > b })
	case ast.OpGreaterThanOrEqual:
		return cmp(func(a, b float64) bool { return a >= b })
	case ast.OpEqual:
		return cmp(func(a, b float64) bool { return a == b })
	case ast.OpNotEqual:
		return cmp(func(a, b float64) bool { return a != b })
	case ast.OpLessThan:
		return cmp(func(a, b float64) bool { return a < b })
	case ast.OpLessThanOrEqual:
		return cmp(func(a, b float64) bool { return a <= b })
	}
	Refuse("script: operator %v", v.Op)
	return nil
}

// cond is num as a condition. As in gcsim, both sides of && and || are always evaluated.
func (c *compiler) cond(ex ast.Expr, sc *scope) func(*Sim) bool {
	switch v := ex.(type) {
	case *ast.Field:
		return c.field(v.Value)
	case *ast.UnaryExpr:
		if v.Op.Typ == ast.LogicNot {
			r := c.cond(v.Right, sc)
			return func(s *Sim) bool { return !r(s) }
		}
	case *ast.BinaryExpr:
		if op := v.Op.Typ; op == ast.LogicAnd || op == ast.LogicOr {
			l, r := c.cond(v.Left, sc), c.cond(v.Right, sc)
			if op == ast.LogicAnd {
				return func(s *Sim) bool { a := l(s); b := r(s); return a && b }
			}
			return func(s *Sim) bool { a := l(s); b := r(s); return a || b }
		}
	}
	f := c.num(ex, sc)
	return func(s *Sim) bool { return f(s).bool() }
}

func (c *compiler) field(path []string) func(*Sim) bool {
	if len(path) == 3 && path[2] == "ready" {
		if k, ok := shortcut.CharNameToKey[path[0]]; ok {
			ch := c.s.Chars[c.s.index(k)]
			switch a := action.StringToAction(path[1]); a {
			case action.ActionSkill, action.ActionBurst:
				return func(*Sim) bool { return ch.ActionReady(a) }
			}
		}
	}
	f := c.numField(path)
	return func(s *Sim) bool { return f(s).bool() }
}

func (c *compiler) numField(path []string) numFn {
	if len(path) == 1 && path[0] == "stam" {
		return func(s *Sim) number { return number{fval: s.stam, isFloat: true} }
	}
	if len(path) == 1 && path[0] == "airborne" {
		return func(s *Sim) number {
			if s.airborne != player.Grounded {
				return number{ival: 1}
			}
			return number{}
		}
	}
	if len(path) == 1 && path[0] == "previous-action" {
		return func(s *Sim) number { return number{ival: int64(s.last.action)} }
	}
	if len(path) == 1 && path[0] == "previous-char" {
		return func(s *Sim) number { return number{ival: int64(s.Chars[s.last.char].Base.Key)} }
	}
	if len(path) == 3 && path[1] == "infusion" {
		if k, ok := shortcut.CharNameToKey[path[0]]; ok {
			ch, key := c.s.Chars[c.s.index(k)], c.s.Key(path[2])
			return func(*Sim) number { return truth(ch.InfusionIsActive(key)) }
		}
	}
	if path[0] == "keys" || path[0] == "action" || len(path) >= 2 && fixed[path[1]] {
		return c.constant(path)
	}
	if len(path) == 3 && path[0] == "gadgets" && path[1] == "crystallizeshard" {
		ele, ok := shardNames[path[2]]
		if !ok {
			Refuse("script: field %v", path)
		}
		return func(s *Sim) number { return number{ival: int64(s.shardsReady(ele))} }
	}
	if f := c.lunar(path); f != nil {
		return f
	}
	if len(path) == 3 && path[0] == "construct" && (path[1] == "count" || path[1] == "duration") {
		if t, ok := construct.ConstructNameToKey[path[2]]; ok && path[1] == "count" {
			return func(s *Sim) number { return number{ival: int64(s.CountConstructs(t))} }
		} else if ok {
			return func(s *Sim) number { return number{ival: int64(s.constructTime(t))} }
		}
	}
	if len(path) == 2 && path[0] == "status" && c.s.foreign(path[1]) { // of the field, not of a character
		return func(*Sim) number { return number{} }
	}
	if len(path) == 3 && path[0] == "element" && path[1] == "t0" {
		if k, ok := auraNames[path[2]]; ok {
			return func(s *Sim) number { return number{fval: s.enemy.shown(k), isFloat: true} }
		}
	}
	if len(path) == 3 && (path[1] == "status" || path[1] == "mods") {
		if k, ok := shortcut.CharNameToKey[path[0]]; ok {
			key, known := c.s.keys[path[2]]
			if !known && c.nobody(path) {
				return func(*Sim) number { return number{} }
			}
			if !known { // no port of this team sets it, which does not say that gcsim does not
				Refuse("script: status %v", path[2])
			}
			ch := c.s.Chars[c.s.index(k)]
			return func(*Sim) number { return number{ival: int64(ch.ModDuration(key))} }
		}
	}
	if k, ok := shortcut.CharNameToKey[path[0]]; ok && len(path) >= 2 {
		if f := c.s.Chars[c.s.index(k)].Numbers[strings.Join(path[1:], ".")]; f != nil {
			return func(*Sim) number { return number{fval: f(), isFloat: true} }
		}
		if f := c.s.Chars[c.s.index(k)].Fields[strings.Join(path[1:], ".")]; f != nil {
			return func(*Sim) number { return number{ival: int64(f())} }
		}
		if f := c.s.Chars[c.s.index(k)].Mixed[strings.Join(path[1:], ".")]; f != nil {
			return func(*Sim) number {
				v, whole := f()
				if whole {
					return number{ival: int64(v)}
				}
				return number{fval: v, isFloat: true}
			}
		}
		if f := c.s.Chars[c.s.index(k)].fact(path[1:]); f != nil {
			return f
		}
	}
	Refuse("script: field %v", path)
	return nil
}

// lunar is what a script asks about the statuses of the field, the dew and the moondrifts.
func (c *compiler) lunar(path []string) numFn {
	whole := func(f func() int) numFn { return func(*Sim) number { return number{ival: int64(f())} } }
	s := c.s
	switch {
	case len(path) == 2 && path[0] == "status":
		if k, ok := s.public[path[1]]; ok {
			return whole(func() int { return s.StatusDuration(k) })
		}
	case len(path) == 3 && path[0] == "construct" && path[2] == "lunar_crystallize":
		switch path[1] {
		case "count":
			return whole(s.Moondrifts)
		case "duration":
			return whole(func() int { return max(s.lunar.driftEnd-s.F, 0) })
		}
	case len(path) == 1:
		switch path[0] {
		case "dew":
			return whole(s.Dew)
		case "verdant-dew":
			return whole(s.VerdantDew)
		case "moonridge-dew":
			return whole(s.MoonridgeDew)
		}
	}
	return nil
}

var shardNames = map[string]attributes.Element{
	"all": attributes.NoElement, "pyro": attributes.Pyro, "hydro": attributes.Hydro, "electro": attributes.Electro, "cryo": attributes.Cryo,
}

var auraNames = map[string]aura{
	"electro": auElectro, "pyro": auPyro, "cryo": auCryo, "hydro": auHydro, "dendro": auDendro, "quicken": auQuicken, "frozen": auFrozen,
}

// shown is what a script sees of an aura.
func (e *enemy) shown(k aura) float64 {
	e.sync()
	if d := e.max(k); d >= zero {
		return d
	}
	return 0
}

// fixed are the facts about a character that a fight does not change.
var fixed = map[string]bool{"id": true, "cons": true, "weapon": true, "sets": true}

func (c *compiler) constant(path []string) numFn {
	x, err := conditional.Eval(c.s.Ref, path)
	if err != nil {
		Refuse("script: %v", err)
	}
	var n number
	switch v := x.(type) {
	case int:
		n.ival = int64(v)
	case float64:
		n = number{fval: v, isFloat: true}
	default:
		Refuse("script: field %v", path)
	}
	return func(*Sim) number { return n }
}

// fact is what gcsim knows about every character.
func (c *Char) fact(path []string) numFn {
	whole := func(n int) number { return number{ival: int64(n)} }
	toFloat := func(x float64) number { return number{fval: x, isFloat: true} }
	if len(path) == 1 {
		switch path[0] {
		case "energy":
			return func(*Sim) number { return toFloat(c.Energy) }
		case "energymax":
			return func(*Sim) number { return toFloat(c.EnergyMax) }
		case "normal":
			return func(*Sim) number { return whole(c.NormalCounter + 1) }
		case "hp":
			return func(*Sim) number { return toFloat(c.HP()) }
		case "hpmax":
			return func(*Sim) number { return toFloat(c.MaxHP()) }
		case "hpratio":
			return func(*Sim) number { return toFloat(c.hp) }
		case "bol":
			return func(*Sim) number { return toFloat(c.debt) }
		case "bolratio":
			return func(*Sim) number { return toFloat(c.debt / c.MaxHP()) }
		case "onfield":
			return func(s *Sim) number { return truth(s.active == c.Index) }
		}
		return nil
	}
	if len(path) == 2 && path[0] == "nightsoul" && c.ns != nil {
		switch path[1] {
		case "state":
			return func(*Sim) number { return truth(c.ns.HasBlessing()) }
		case "points":
			return func(*Sim) number { return toFloat(c.ns.points) }
		case "duration":
			return func(*Sim) number { return whole(c.ns.Duration()) }
		}
	}
	a := action.StringToAction(path[0])
	if len(path) == 2 && path[1] == "ready" {
		switch a {
		case action.ActionSwap:
			return func(s *Sim) number { return truth(s.swapCD == 0 || s.active == c.Index) }
		case action.ActionDash:
			return func(*Sim) number { return truth(c.ActionReady(a)) }
		}
	}
	if len(path) != 2 || a != action.ActionSkill && a != action.ActionBurst {
		return nil
	}
	switch path[1] {
	case "cd":
		return func(*Sim) number { return whole(c.Cooldown(a)) }
	case "charge":
		return func(*Sim) number { return whole(c.Charges(a)) }
	}
	return nil
}

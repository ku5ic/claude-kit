package bashguard

import (
	"mvdan.cc/sh/v3/syntax"
	"slices"
)

// inner collects the statements nested anywhere under n: substitution
// bodies and compound-command bodies.
func (c *collector) inner(src string, n syntax.Node) {
	if n == nil {
		return
	}
	syntax.Walk(n, func(node syntax.Node) bool {
		if c.skipSubst && c.depth == 0 && isSubst(node) {
			return false
		}
		var stmts []*syntax.Stmt
		end := c.substEnd
		switch v := node.(type) {
		case *syntax.Stmt:
			c.stmt(src, v)
			return false
		case *syntax.ForClause, *syntax.WhileClause, *syntax.RepeatClause:
			c.inLoop(src, v)
			return false
		case *syntax.Subshell:
			stmts = v.Stmts
		case *syntax.CmdSubst:
			stmts, end = v.Stmts, int(v.End().Offset())
		case *syntax.ProcSubst:
			stmts, end = v.Stmts, int(v.End().Offset())
		case *syntax.FuncDecl, *syntax.IfClause, *syntax.CaseClause:
			c.branching(src, v)
			return false
		default:
			return true
		}
		saved := c.substEnd
		c.substEnd = end
		c.openSubshell()
		c.stmts(src, stmts)
		c.closeSubshell()
		c.substEnd = saved
		return false
	})
}

// branching collects a function, if, or case, each part of it that may be
// skipped in a block of its own.
func (c *collector) branching(src string, node syntax.Node) {
	switch v := node.(type) {
	case *syntax.FuncDecl:
		// zsh runs an anonymous function at once, its arguments as $@.
		c.unparsed = c.unparsed || len(v.Args) > 0
		outer := c.fn == 0
		if outer {
			c.fns++
			c.fn = c.fns
		}
		c.imply(Call{defines: funcNames(v)})
		c.inBlock(func() { c.stmt(src, v.Body) })
		if outer {
			c.fn = 0
		}
	case *syntax.IfClause:
		// Its condition runs whenever it does.
		c.stmts(src, v.Cond)
		c.inBlock(func() { c.stmts(src, v.Then) })
		if v.Else != nil {
			c.inBlock(func() { c.inner(src, v.Else) })
		}
	case *syntax.CaseClause:
		c.inner(src, v.Word)
		for _, item := range v.Items {
			for _, pattern := range item.Patterns {
				c.inner(src, pattern)
			}
			c.inBlock(func() { c.stmts(src, item.Stmts) })
		}
	}
}

// funcNames is each name f declares, since zsh takes more than one.
func funcNames(f *syntax.FuncDecl) []string {
	names := make([]string, 0, len(f.Names)+1)
	if f.Name != nil {
		names = append(names, f.Name.Value)
	}
	for _, name := range f.Names {
		names = append(names, name.Value)
	}
	return names
}

// isSubst is whether node is a command or process substitution.
func isSubst(node syntax.Node) bool {
	switch node.(type) {
	case *syntax.CmdSubst, *syntax.ProcSubst:
		return true
	}
	return false
}

// inBlock collects statements that may be skipped together, such as a branch, a
// loop's body, or the right of an &&, as a block of their own.
func (c *collector) inBlock(collect func()) {
	outer := c.blocks
	c.enterBlock()
	collect()
	c.blocks = outer
}

func (c *collector) enterBlock() {
	c.blockIDs++
	c.blocks = append(slices.Clone(c.blocks), c.blockIDs)
}

// openSubshell enters a subshell with an id of its own, so a walk over
// the segments can tell where it ends; closeSubshell leaves it.
func (c *collector) openSubshell() {
	c.scopeIDs++
	c.scopes = append(c.scopes, c.scopeIDs)
	c.subshell++
	c.outerGates = append(c.outerGates, c.gatedAt)
	c.gatedAt = c.gated
	c.enterBlock()
	c.exitTraps = append(c.exitTraps, nil)
}

// closeSubshell first parses the EXIT traps set in the subshell, which may
// not run, inside it: they fire as it ends. One may set another, read in turn.
func (c *collector) closeSubshell() {
	top := len(c.exitTraps) - 1
	c.conditional++
	c.gated++
	for i := range len(c.exitTraps[top]) {
		c.inBlock(func() { c.parse(c.exitTraps[top][i], c.depth+1) })
	}
	c.conditional--
	c.gated--
	c.exitTraps = c.exitTraps[:top]
	c.scopes = c.scopes[:len(c.scopes)-1]
	c.subshell--
	c.blocks = c.blocks[:len(c.blocks)-1]
	last := len(c.outerGates) - 1
	c.gatedAt, c.outerGates = c.outerGates[last], c.outerGates[:last]
}

// inLoop collects a for, while, until, or repeat loop's parts under a loop id.
// A loop nested in another takes the outer one's id, since the outer pass
// reruns it too.
func (c *collector) inLoop(src string, loop syntax.Node) {
	outer, forVars := c.loop == 0, c.forVars
	if outer {
		c.loops++
		c.loop, c.loopWords = c.loops, map[string][]string{}
	}
	var body []*syntax.Stmt
	switch l := loop.(type) {
	case *syntax.ForClause:
		names := c.forWords(src, l)
		c.inner(src, l.Loop)
		c.forVars = slices.Concat(forVars, names)
		body = l.Do
	case *syntax.WhileClause:
		c.stmts(src, l.Cond)
		body = l.Do
	case *syntax.RepeatClause:
		c.inner(src, l.Count)
		body = l.Do
	}
	c.inBlock(func() { c.stmts(src, body) })
	c.forVars = forVars
	if outer {
		c.loop, c.loopWords = 0, nil
	}
}

// forWords records the literal words f's variable takes, and returns that
// variable's name. zsh's forms, with
// words in parens or more than one variable, ask: 3.14.1 of the parser
// refused them, and a variable in an argument goes unchecked.
func (c *collector) forWords(src string, f *syntax.ForClause) (vars []string) {
	iter, ok := f.Loop.(*syntax.WordIter)
	if !ok {
		return nil
	}
	c.unparsed = c.unparsed || iter.Lparen.IsValid() || len(iter.Names) > 0
	names := iter.Names
	if iter.Name != nil {
		names = []*syntax.Lit{iter.Name}
	}
	words := make([]Word, 0, len(iter.Items))
	for _, w := range iter.Items {
		words = append(words, wordOf(src, w))
	}
	for _, name := range names {
		vars = append(vars, name.Value)
		c.imply(Call{takes: &loopVar{name.Value, words}})
	}
	for _, w := range iter.Items {
		if !literal(w.Parts) {
			continue
		}
		for _, name := range names {
			c.loopWords[name.Value] = append(c.loopWords[name.Value], wordValue(src, w))
		}
	}
	return vars
}

// pipeline flattens a | or |& chain (or a lone command, or a redirect
// alone) into its parts; nil for anything else.
func pipeline(s *syntax.Stmt) []*syntax.Stmt {
	switch cmd := s.Cmd.(type) {
	case *syntax.CallExpr, *syntax.DeclClause, nil:
		return []*syntax.Stmt{s}
	case *syntax.TimeClause:
		// curl x | time sh feeds sh like any stage; a bare time has no
		// statement.
		if cmd.Stmt == nil {
			return nil
		}
		return pipeline(cmd.Stmt)
	case *syntax.BinaryCmd:
		if cmd.Op != syntax.Pipe && cmd.Op != syntax.PipeAll {
			return nil
		}
		left := pipeline(cmd.X)
		if left == nil {
			left = []*syntax.Stmt{cmd.X}
		}
		right := pipeline(cmd.Y)
		if right == nil {
			right = []*syntax.Stmt{cmd.Y}
		}
		return append(left, right...)
	}
	return nil
}

// startsCoproc is whether s is a coproc: a clause in bash, and in zsh, whose
// parser has none, a word in front of a pipeline.
func startsCoproc(s *syntax.Stmt) bool {
	switch cmd := s.Cmd.(type) {
	case *syntax.CoprocClause:
		return true
	case *syntax.CallExpr:
		return len(cmd.Args) > 0 && cmd.Args[0].Lit() == "coproc"
	case *syntax.BinaryCmd:
		return (cmd.Op == syntax.Pipe || cmd.Op == syntax.PipeAll) && startsCoproc(cmd.X)
	}
	return false
}

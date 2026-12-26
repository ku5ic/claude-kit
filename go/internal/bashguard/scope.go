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
			return c.inLoop(src, v)
		case *syntax.Subshell:
			stmts = v.Stmts
		case *syntax.CmdSubst:
			stmts, end = v.Stmts, int(v.End().Offset())
		case *syntax.ProcSubst:
			stmts, end = v.Stmts, int(v.End().Offset())
		case *syntax.FuncDecl:
			// zsh runs an anonymous function at once, its arguments as $@.
			c.unparsed = c.unparsed || len(v.Args) > 0
			return true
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

// isSubst is whether node is a command or process substitution.
func isSubst(node syntax.Node) bool {
	switch node.(type) {
	case *syntax.CmdSubst, *syntax.ProcSubst:
		return true
	}
	return false
}

// openSubshell enters a subshell with an id of its own, so a walk over
// the segments can tell where it ends; closeSubshell leaves it.
func (c *collector) openSubshell() {
	c.scopeIDs++
	c.scopes = append(c.scopes, c.scopeIDs)
	c.subshell++
	c.exitTraps = append(c.exitTraps, nil)
}

// closeSubshell first parses the EXIT traps set in the subshell, which may
// not run, inside it: they fire as it ends. One may set another, read in turn.
func (c *collector) closeSubshell() {
	top := len(c.exitTraps) - 1
	c.conditional++
	for i := range len(c.exitTraps[top]) {
		c.parse(c.exitTraps[top][i], c.depth+1)
	}
	c.conditional--
	c.exitTraps = c.exitTraps[:top]
	c.scopes = c.scopes[:len(c.scopes)-1]
	c.subshell--
}

// inLoop collects an outermost for, while, until, or repeat loop's parts under a
// loop id of their own, and reports whether the walk should descend: a loop
// nested in another takes the outer one's id, since the outer pass reruns
// it too.
func (c *collector) inLoop(src string, loop syntax.Node) bool {
	nested := c.loop != 0
	if !nested {
		c.loops++
		c.loop, c.loopWords = c.loops, map[string][]string{}
	}
	if f, ok := loop.(*syntax.ForClause); ok {
		c.forWords(src, f)
	}
	if nested {
		return true
	}
	switch l := loop.(type) {
	case *syntax.ForClause:
		c.inner(src, l.Loop)
		c.stmts(src, l.Do)
	case *syntax.WhileClause:
		c.stmts(src, append(slices.Clone(l.Cond), l.Do...))
	case *syntax.RepeatClause:
		c.inner(src, l.Count)
		c.stmts(src, l.Do)
	}
	c.loop, c.loopWords = 0, nil
	return false
}

// forWords records the literal words f's variable takes. zsh's forms, with
// words in parens or more than one variable, ask: 3.14.1 of the parser
// refused them, and a variable in an argument goes unchecked.
func (c *collector) forWords(src string, f *syntax.ForClause) {
	iter, ok := f.Loop.(*syntax.WordIter)
	if !ok {
		return
	}
	c.unparsed = c.unparsed || iter.Lparen.IsValid() || len(iter.Names) > 0
	names := iter.Names
	if iter.Name != nil {
		names = []*syntax.Lit{iter.Name}
	}
	for _, w := range iter.Items {
		if !literal(w.Parts) {
			continue
		}
		for _, name := range names {
			c.loopWords[name.Value] = append(c.loopWords[name.Value], wordValue(src, w))
		}
	}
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

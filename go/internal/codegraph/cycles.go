package codegraph

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// writeCycles writes each cycle's production edges to out under a header
// row, numbered, with the file that holds most of each edge's imports.
func (r depsResult) writeCycles(out io.Writer) {
	fmt.Fprintln(out, "cycle\tprod_imports\tsource\ttarget\ttop_prod_file")
	edges := slices.SortedFunc(maps.Keys(r.prodFiles), pair.compare)
	for i, group := range cycles(edges) {
		for _, e := range edges {
			if slices.Contains(group, e.a) && slices.Contains(group, e.b) {
				files := r.prodFiles[e]
				fmt.Fprintf(out, "%d\t%d\t%s\t%s\t%s\n", i+1, sum(files), e.a, e.b, byCount(files, strings.Compare)[0])
			}
		}
	}
}

// cycles is each group of two or more modules that all reach one another
// over edges, its modules sorted, the groups by their first module.
func cycles(edges []pair) [][]string {
	f := cycleFinder{next: map[string][]string{}, index: map[string]int{}, low: map[string]int{}}
	for _, e := range edges {
		f.next[e.a] = append(f.next[e.a], e.b)
	}
	for _, e := range edges {
		if f.index[e.a] == 0 {
			f.visit(e.a)
		}
	}
	slices.SortFunc(f.groups, slices.Compare)
	return f.groups
}

// cycleFinder is Tarjan's strongly connected components: a module's index
// is the order it was visited in, from 1, and its low the smallest index
// it reaches among the modules still on the stack.
type cycleFinder struct {
	next       map[string][]string
	index, low map[string]int
	stack      []string
	groups     [][]string
}

func (f *cycleFinder) visit(m string) {
	f.index[m] = len(f.index) + 1
	f.low[m] = f.index[m]
	f.stack = append(f.stack, m)
	for _, n := range f.next[m] {
		if f.index[n] == 0 {
			f.visit(n)
			f.low[m] = min(f.low[m], f.low[n])
		} else if slices.Contains(f.stack, n) {
			f.low[m] = min(f.low[m], f.index[n])
		}
	}
	if f.low[m] != f.index[m] {
		return
	}
	at := slices.Index(f.stack, m)
	group := slices.Sorted(slices.Values(f.stack[at:]))
	f.stack = f.stack[:at]
	if len(group) > 1 {
		f.groups = append(f.groups, group)
	}
}

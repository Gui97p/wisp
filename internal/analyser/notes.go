package analyser

import (
	"sort"

	"github.com/Gui97p/wisp/internal/ast"
)

type ResolvedNote struct {
	Key   string
	Type  *StructType
	Value ConstValue
}

func ModuleNote(mt *ModuleType) (*Symbol, *StructType, bool) {
	names := make([]string, 0, len(mt.Exports))
	for name := range mt.Exports {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		sym := mt.Exports[name]
		if sym == nil || sym.Kind != STRUCT {
			continue
		}
		if st, ok := sym.Type.(*StructType); ok && st.Note {
			return sym, st, true
		}
	}
	return nil, nil, false
}

func moduleNote(mt *ModuleType) (*StructType, bool) {
	names := make([]string, 0, len(mt.Exports))
	for name := range mt.Exports {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		sym := mt.Exports[name]
		if sym == nil || sym.Kind != STRUCT {
			continue
		}
		if st, ok := sym.Type.(*StructType); ok && st.Note {
			return st, true
		}
	}
	return nil, false
}

func (a *Analyser) noteKeys(scope *Scope) []string {
	return scope.names(func(sym *Symbol) bool {
		if sym.Kind != MODULE {
			return false
		}
		mt, ok := sym.Type.(*ModuleType)
		if !ok {
			return false
		}
		_, has := moduleNote(mt)
		return has
	})
}

func (a *Analyser) resolveNotes(scope *Scope, notes []ast.Note) []ResolvedNote {
	var out []ResolvedNote
	seen := map[string]bool{}
	for _, note := range notes {
		at := ast.Position{Line: note.Line, Col: note.Col, EndLine: note.EndLine, EndCol: note.EndCol}
		sym, found := scope.Resolve(note.Key)
		if !found || sym.Kind != MODULE {
			d := a.errorRange(at, "unknown note %s", note.Key)
			a.suggest(d, note.Key, a.noteKeys(scope))
			continue
		}
		sym.Used = true
		mt, ok := sym.Type.(*ModuleType)
		if !ok {
			continue
		}
		st, ok := moduleNote(mt)
		if !ok {
			a.errorRange(at, "the module %s declares no note", note.Key).
				WithHelp("a module offers notes with `note Name { ... }`")
			continue
		}
		if seen[note.Key] {
			a.errorRange(at, "the note %s is written twice on the same member", note.Key)
			continue
		}
		seen[note.Key] = true
		value, ok := a.noteValue(st, note)
		if !ok {
			continue
		}
		out = append(out, ResolvedNote{Key: note.Key, Type: st, Value: value})
	}
	return out
}

func (a *Analyser) noteValue(st *StructType, note ast.Note) (ConstValue, bool) {
	out := ConstValue{Kind: ConstStruct, Type: st, Elems: make([]ConstValue, len(st.Order))}
	for i, name := range st.Order {
		zero, ok := zeroValue(st.Fields[name])
		if !ok {
			return ConstValue{}, false
		}
		out.Elems[i] = zero
	}
	set := map[string]bool{}
	good := true
	for index, item := range note.Items {
		at := ast.Position{Line: item.Line, Col: item.Col, EndLine: item.EndLine, EndCol: item.EndCol}
		field := item.Field
		value := item.Value
		switch {
		case item.Flag:
			tp, exists := st.Fields[field]
			if exists && isBoolType(tp) {
				if set[field] {
					a.errorRange(at, "%s is set twice in the note", field)
					good = false
				}
				set[field] = true
				a.setNoteField(st, &out, field, ConstValue{Kind: ConstBool, Bool: true})
				continue
			}
			if exists {
				a.errorRange(at, "%s is not a flag: write `%s = value`", field, field)
				good = false
				continue
			}
			if index == 0 && len(st.Order) > 0 {
				ident := &ast.IdentLiteral{Value: field}
				ident.SetPos(item.Line, item.Col)
				ident.SetEndPos(item.EndLine, item.EndCol)
				field, value = st.Order[0], ident
				break
			}
			d := a.errorRange(at, "%s has no field %s", st.Name, field)
			a.suggest(d, field, st.Order)
			good = false
			continue
		case field == "":
			if len(st.Order) == 0 {
				a.errorRange(at, "%s has no fields to give a value to", st.Name)
				good = false
				continue
			}
			if index != 0 {
				a.errorRange(at, "a value without a name can only come first in the note")
				good = false
				continue
			}
			field = st.Order[0]
		default:
			if _, exists := st.Fields[field]; !exists {
				d := a.errorRange(at, "%s has no field %s", st.Name, field)
				a.suggest(d, field, st.Order)
				good = false
				continue
			}
		}
		if set[field] {
			a.errorRange(at, "%s is set twice in the note", field)
			good = false
			continue
		}
		set[field] = true
		tp := st.Fields[field]
		a.checkExpr(value)
		constant, ok := a.evalConst(value)
		if !ok {
			a.errorRange(at, "the value of %s in a note must be a constant", field)
			good = false
			continue
		}
		converted, can := a.fitConst(constant, tp)
		if !can || !noteKindFits(converted, tp) {
			a.errorRange(at, "%s is %s, and this value does not fit it", field, tp.String())
			good = false
			continue
		}
		a.setNoteField(st, &out, field, converted)
	}
	return out, good
}

func noteKindFits(value ConstValue, tp Type) bool {
	prim, ok := underlying(tp).(PrimitiveType)
	if !ok {
		return false
	}
	switch {
	case prim.Name == "bool":
		return value.Kind == ConstBool
	case prim.Name == "string":
		return value.Kind == ConstString
	case isFloatName(prim.Name):
		return value.Kind == ConstFloat || value.Kind == ConstInt
	case isInteger(prim):
		return value.Kind == ConstInt
	}
	return false
}

func isBoolType(tp Type) bool {
	prim, ok := underlying(tp).(PrimitiveType)
	return ok && prim.Name == "bool"
}

func (a *Analyser) setNoteField(st *StructType, out *ConstValue, field string, value ConstValue) {
	for i, name := range st.Order {
		if name == field {
			out.Elems[i] = value
			return
		}
	}
}

func (s *StructType) setNotes(member string, notes []ResolvedNote) {
	if len(notes) == 0 {
		return
	}
	if s.Notes == nil {
		s.Notes = map[string][]ResolvedNote{}
	}
	s.Notes[member] = notes
}

package ast

import (
	"reflect"
	"sync"
)

var implementsCache sync.Map

func isNodeType(t reflect.Type) bool {
	if cached, ok := implementsCache.Load(t); ok {
		return cached.(bool)
	}
	ok := t.Implements(nodeType)
	implementsCache.Store(t, ok)
	return ok
}

var exportedCache sync.Map

func exportedFields(t reflect.Type) []int {
	if cached, ok := exportedCache.Load(t); ok {
		return cached.([]int)
	}
	var fields []int
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).IsExported() {
			fields = append(fields, i)
		}
	}
	exportedCache.Store(t, fields)
	return fields
}

func scalarKind(k reflect.Kind) bool {
	return k != reflect.Pointer && k != reflect.Interface && k != reflect.Struct && k != reflect.Slice && k != reflect.Map && k != reflect.Array
}


type CloneOptions struct {
	Replace func(Node) (Node, bool)
	At      *Position
	Remap   func(line, col int) (int, int)
}

var positionCache sync.Map

func positionFields(t reflect.Type) [4]int {
	if cached, ok := positionCache.Load(t); ok {
		return cached.([4]int)
	}
	var idx [4]int
	for k, name := range [4]string{"Line", "Col", "EndLine", "EndCol"} {
		idx[k] = -1
		if field, ok := t.FieldByName(name); ok && len(field.Index) == 1 && field.Type.Kind() == reflect.Int {
			idx[k] = field.Index[0]
		}
	}
	positionCache.Store(t, idx)
	return idx
}

func remapPositions(v reflect.Value, remap func(line, col int) (int, int)) {
	idx := positionFields(v.Type())
	pair := func(l, c int) {
		if l < 0 || c < 0 {
			return
		}
		line, col := v.Field(l), v.Field(c)
		if line.Int() == 0 {
			return
		}
		newLine, newCol := remap(int(line.Int()), int(col.Int()))
		line.SetInt(int64(newLine))
		col.SetInt(int64(newCol))
	}
	pair(idx[0], idx[1])
	pair(idx[2], idx[3])
}

func Clone[T Node](node T, options CloneOptions) T {
	copied := cloneValue(reflect.ValueOf(node), options)
	return copied.Interface().(T)
}

var nodePosType = reflect.TypeOf(NodePos{})
var nodeType = reflect.TypeOf((*Node)(nil)).Elem()

func cloneValue(v reflect.Value, options CloneOptions) reflect.Value {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		copied := reflect.New(v.Type().Elem())
		copied.Elem().Set(cloneValue(v.Elem(), options))
		return copied
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		if options.Replace != nil && v.Elem().Kind() == reflect.Pointer && isNodeType(v.Elem().Type()) && !v.Elem().IsNil() {
			if replacement, ok := options.Replace(v.Elem().Interface().(Node)); ok {
				replaced := reflect.ValueOf(replacement)
				if replaced.Type().AssignableTo(v.Type()) {
					result := reflect.New(v.Type()).Elem()
					result.Set(replaced)
					return result
				}
			}
		}
		copied := cloneValue(v.Elem(), options)
		result := reflect.New(v.Type()).Elem()
		result.Set(copied)
		return result
	case reflect.Struct:
		copied := reflect.New(v.Type()).Elem()
		for _, i := range exportedFields(v.Type()) {
			if f := v.Field(i); scalarKind(f.Kind()) {
				copied.Field(i).Set(f)
			} else {
				copied.Field(i).Set(cloneValue(f, options))
			}
		}
		if options.Remap != nil {
			remapPositions(copied, options.Remap)
		}
		if v.Type() == nodePosType && options.At != nil {
			copied.FieldByName("Line").SetInt(int64(options.At.Line))
			copied.FieldByName("Col").SetInt(int64(options.At.Col))
			copied.FieldByName("EndLine").SetInt(int64(options.At.EndLine))
			copied.FieldByName("EndCol").SetInt(int64(options.At.EndCol))
		}
		return copied
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		copied := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		if scalarKind(v.Type().Elem().Kind()) {
			reflect.Copy(copied, v)
			return copied
		}
		for i := 0; i < v.Len(); i++ {
			copied.Index(i).Set(cloneValue(v.Index(i), options))
		}
		return copied
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		copied := reflect.MakeMapWithSize(v.Type(), v.Len())
		for _, key := range v.MapKeys() {
			copied.SetMapIndex(key, cloneValue(v.MapIndex(key), options))
		}
		return copied
	}
	return v
}

func Inspect(node Node, visit func(Node) bool) {
	inspectValue(reflect.ValueOf(node), visit)
}

func inspectValue(v reflect.Value, visit func(Node) bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		if isNodeType(v.Type()) {
			if !visit(v.Interface().(Node)) {
				return
			}
		}
		inspectValue(v.Elem(), visit)
	case reflect.Interface:
		if !v.IsNil() {
			inspectValue(v.Elem(), visit)
		}
	case reflect.Struct:
		for _, i := range exportedFields(v.Type()) {
			if f := v.Field(i); !scalarKind(f.Kind()) {
				inspectValue(f, visit)
			}
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			inspectValue(v.Index(i), visit)
		}
	}
}

var typeRefType = reflect.TypeOf(TypeRef{})

// Mentions adds to into every name that node uses as a value and the module
// part of every qualified type it names, which is where a module alias shows up.
func Mentions(node Node, into map[string]bool) {
	mentionsOf(reflect.ValueOf(node), into)
}

func mentionsOf(v reflect.Value, into map[string]bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		if ident, ok := v.Interface().(*IdentLiteral); ok {
			into[ident.Value] = true
		}
		mentionsOf(v.Elem(), into)
	case reflect.Interface:
		if !v.IsNil() {
			mentionsOf(v.Elem(), into)
		}
	case reflect.Struct:
		if v.Type() == typeRefType {
			if module := v.FieldByName("Module").String(); module != "" {
				into[module] = true
			}
		}
		for _, i := range exportedFields(v.Type()) {
			if f := v.Field(i); !scalarKind(f.Kind()) {
				mentionsOf(f, into)
			}
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			mentionsOf(v.Index(i), into)
		}
	}
}

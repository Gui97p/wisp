package lsp

import (
	"regexp"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

const (
	layers   = `(?:\*|\[[^\[\]]*\])*`
	typeName = layers + `(?:[A-Za-z_]\w*\.)?[A-Za-z_]?\w*`
	funcHead = `\bfunc\s+(?:\([^)]*\)\s*)?[A-Za-z_]\w*\s*`
)

var (
	structHeader    = regexp.MustCompile(`(?:^|[\s;}])struct\s+([A-Za-z_]\w*)$`)
	enumHeader      = regexp.MustCompile(`(?:^|[\s;}])enum\s+[A-Za-z_]\w*$`)
	funcHeader      = regexp.MustCompile(funcHead + `$`)
	returnHeader    = regexp.MustCompile(funcHead + `\((?:[^()]|\([^()]*\))*\)\s*!?\s*$`)
	typeSegment     = regexp.MustCompile(`^` + typeName + `$`)
	qualifiedType   = regexp.MustCompile(`^` + layers + `([A-Za-z_]\w*)\.`)
	mapTail         = regexp.MustCompile(`\bmap\[[^\[\]]*\]` + typeName + `$`)
	lambdaFirst     = regexp.MustCompile(`^\s*` + layers + `[A-Za-z_][\w.]*\s+[A-Za-z_]\w*\s*$`)
	returnTail      = regexp.MustCompile(`^(?:public\s+)?(?:extern\s+)?` + funcHead + `\((?:[^()]|\([^()]*\))*\)\s*!?\s*(` + typeName + `)$`)
	namePosition    = regexp.MustCompile(`^` + layers + `[\w.]+\s+\w*$`)
	declarationHead = regexp.MustCompile(`^(?:(?:public|extern)\s+)*`)
)

var topLevelKeywords = []string{"func", "struct", "enum", "type", "interface", "const", "import", "public", "internal", "private", "extern", "var"}

type typeContext struct {
	typing     bool
	interfaces bool
	topLevel   bool
	own        string
	module     string
}

func typingType(segment string) (typeContext, bool) {
	segment = strings.TrimLeft(segment, " \t")
	if !typeSegment.MatchString(segment) {
		return typeContext{}, false
	}
	ctx := typeContext{typing: true}
	if m := qualifiedType.FindStringSubmatch(segment); m != nil {
		ctx.module = m[1]
	}
	return ctx, true
}

func afterLast(text, separators string) string {
	return text[strings.LastIndexAny(text, separators)+1:]
}

var castTyping = regexp.MustCompile(`^[?*](?:[?*]|\[[^\[\]]*\])*((?:[A-Za-z_]\w*\.)?[A-Za-z_]?\w*)$`)

var implementsTyping = regexp.MustCompile(`\bimplements\s+(?:[A-Za-z_][\w.]*(?:<[^<>{};]*>)?\s*,\s*)*([A-Za-z_][\w.]*)?$`)

func typeContextAt(text string) (typeContext, bool) {
	if m := implementsTyping.FindStringSubmatch(afterLast(text, ";{}")); m != nil {
		ctx, _ := typingType(m[1])
		ctx.typing, ctx.interfaces = true, true
		return ctx, true
	}

	if m := mapTail.FindString(text); m != "" {
		if ctx, ok := typingType(m[strings.LastIndex(m, "]")+1:]); ok {
			return ctx, true
		}
	}

	index, char, open := innermostBracket(text)
	if !open {
		return topLevelContext(afterLast(text, ";}"))
	}

	header := strings.TrimRight(text[:index], " \t\r\n")
	body := text[index+1:]

	switch char {
	case '{':
		if enumHeader.MatchString(header) {
			return typeContext{}, true
		}
		m := structHeader.FindStringSubmatch(header)
		if m == nil {
			return typeContext{}, false
		}
		segment := afterLast(body, ";\n")
		if strings.Contains(segment, ",") {
			return typeContext{own: m[1]}, true
		}
		ctx, _ := typingType(segment)
		ctx.own = m[1]
		return ctx, true
	case '(':
		if m := castTyping.FindStringSubmatch(body); m != nil {
			ctx, _ := typingType(m[1])
			return ctx, true
		}
		switch {
		case funcHeader.MatchString(header), returnHeader.MatchString(header):
			segment := afterLast(body, ",")
			if strings.Contains(segment, "=") {
				return typeContext{}, false
			}
			ctx, _ := typingType(segment)
			return ctx, true
		}
		if i := strings.LastIndex(body, ","); i >= 0 && lambdaFirst.MatchString(body[:strings.Index(body, ",")]) {
			ctx, _ := typingType(body[i+1:])
			return ctx, true
		}
	}
	return typeContext{}, false
}

func topLevelContext(segment string) (typeContext, bool) {
	segment = strings.TrimLeft(segment, " \t\r\n")

	if m := returnTail.FindStringSubmatch(segment); m != nil {
		ctx, _ := typingType(m[1])
		return ctx, true
	}

	declaration := declarationHead.ReplaceAllString(segment, "")
	if typeSegment.MatchString(declaration) {
		ctx, _ := typingType(declaration)
		ctx.topLevel = !strings.HasPrefix(declaration, "*") && !strings.HasPrefix(declaration, "[") && !strings.Contains(declaration, ".")
		return ctx, true
	}
	if namePosition.MatchString(declaration) {
		return typeContext{}, true
	}
	return typeContext{}, false
}

func isTypeSymbol(sym *analyser.Symbol) bool {
	return sym.Kind == analyser.STRUCT || sym.Kind == analyser.TYPE || sym.Kind == analyser.INTERFACE
}

func typeItems(info *analyser.Info, line, col int, ctx typeContext) []protocol.CompletionItem {
	items := []protocol.CompletionItem{}

	if ctx.module != "" {
		if info == nil {
			return items
		}
		owner, ok := scopeAt(info, line, col).Resolve(ctx.module)
		if !ok {
			return items
		}
		if mt, isModule := owner.Type.(*analyser.ModuleType); isModule {
			for _, ex := range mt.Exports {
				if isTypeSymbol(ex) && (!ctx.interfaces || ex.Kind == analyser.INTERFACE) {
					items = append(items, symbolItem(ex, ""))
				}
			}
		}
		if st, isStruct := owner.Type.(*analyser.StructType); isStruct && st.Sum != nil {
			for _, variant := range st.Sum.Variants {
				items = append(items, item(variant.Name, protocol.CompletionItemKindEnumMember, "payload of "+st.Name+"."+variant.Name))
			}
		}
		return items
	}

	if ctx.interfaces {
		if info != nil {
			for _, sym := range scopeAt(info, line, col).Visible() {
				if sym.Kind == analyser.INTERFACE || sym.Kind == analyser.MODULE {
					items = append(items, symbolItem(sym, ""))
				}
			}
		}
		return items
	}

	if ctx.topLevel {
		for _, k := range topLevelKeywords {
			items = append(items, item(k, protocol.CompletionItemKindKeyword, ""))
		}
	}

	for _, p := range primitiveNames {
		items = append(items, item(p, protocol.CompletionItemKindClass, "type"))
	}

	seen := map[string]bool{}
	if info != nil {
		for _, sym := range scopeAt(info, line, col).Visible() {
			if isTypeSymbol(sym) || sym.Kind == analyser.MODULE {
				seen[sym.Name] = true
				items = append(items, symbolItem(sym, ""))
			}
		}
	}

	if info != nil {
		items = append(items, importedTypeItems(scopeAt(info, line, col))...)
	}

	if ctx.own != "" && !seen[ctx.own] {
		items = append(items, item(ctx.own, protocol.CompletionItemKindStruct, "struct"))
	}
	return items
}

func importedTypeItems(scope *analyser.Scope) []protocol.CompletionItem {
	var items []protocol.CompletionItem
	for _, sym := range scope.Visible() {
		mt, isModule := sym.Type.(*analyser.ModuleType)
		if sym.Kind != analyser.MODULE || !isModule {
			continue
		}
		for _, ex := range mt.Exports {
			if !isTypeSymbol(ex) {
				continue
			}
			it := symbolItem(ex, "")
			it.Label = sym.Name + "." + ex.Name
			it.FilterText = ptr(ex.Name)
			it.SortText = ptr("y" + ex.Name)
			items = append(items, it)
		}
	}
	return items
}

var (
	genericDeclHeader = regexp.MustCompile(`(?:\bstruct\s+|\bfunc\s+(?:\([^)]*\)\s*)?|\bfunc\s*\(\s*\*?)$`)
	genericName       = regexp.MustCompile(`((?:[A-Za-z_]\w*\.)?[A-Za-z_]\w*)$`)
)

func genericArgsContext(text string, info *analyser.Info, line, col int) (typeContext, bool) {
	open, depth := -1, 0
scan:
	for i := len(text) - 1; i >= 0; i-- {
		switch c := text[i]; {
		case c == '>':
			depth++
		case c == '<':
			if depth == 0 {
				open = i
				break scan
			}
			depth--
		case c == '_' || c == '.' || c == ',' || c == ' ' || c == '\t' || c == '*' || c == '[' || c == ']' || c == '?',
			c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		default:
			return typeContext{}, false
		}
	}
	if open < 0 {
		return typeContext{}, false
	}

	head := text[:open]
	m := genericName.FindStringSubmatch(head)
	if m == nil {
		return typeContext{}, false
	}
	before := head[:len(head)-len(m[1])]
	if genericDeclHeader.MatchString(before) {
		segment := afterLast(text[open+1:], ",")
		if strings.ContainsAny(strings.TrimLeft(segment, " \t"), " \t") {
			return typeContext{}, true
		}
		ctx, _ := typingType(segment)
		ctx.typing = true
		return ctx, true
	}
	if info == nil {
		return typeContext{}, false
	}

	scope := scopeAt(info, line, col)
	var sym *analyser.Symbol
	if module, name, qualified := strings.Cut(m[1], "."); qualified {
		owner, found := scope.Resolve(module)
		if !found {
			return typeContext{}, false
		}
		if mt, isModule := owner.Type.(*analyser.ModuleType); isModule {
			sym = mt.Exports[name]
		}
	} else if found, ok := scope.Resolve(m[1]); ok {
		sym = found
	}
	if sym == nil || sym.Generic == nil {
		return typeContext{}, false
	}

	ctx, _ := typingType(afterLast(text[open+1:], ",<"))
	ctx.typing = true
	return ctx, true
}

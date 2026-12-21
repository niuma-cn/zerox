package errtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/niuma-cn/zerox/errs"
)

type errorT interface {
	Helper()
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

type CatalogSpec struct {
	Service         string
	Project         int
	PrefixModules   map[string]int
	StatusOverrides map[string]int
	SourcePath      string
}

func (s CatalogSpec) sourcePath() string {
	if s.SourcePath == "" {
		return "xerr.go"
	}

	return s.SourcePath
}

type catalogEntry struct {
	name   string
	module int
	seq    int
	msg    string
	code   int
	doc    string
	ctor   string
	status int
}

var codeInComment = regexp.MustCompile(`[（(](\d{6})[）)]`)

func Catalog(t *testing.T, spec CatalogSpec) {
	t.Helper()

	entries, allSeqs, usedSeqs := parseCatalog(t, spec)

	if len(entries) == 0 {
		t.Fatal("未从 " + spec.sourcePath() + " 解析到任何业务错误，解析规则可能失效")
	}

	t.Run("码值与三段的格式", func(t *testing.T) { checkFormat(t, spec, entries) })
	t.Run("码值与文案唯一", func(t *testing.T) { checkUnique(t, entries) })
	t.Run("HTTP 状态与模块约定一致", func(t *testing.T) { checkStatus(t, spec, entries) })
	t.Run("命名前缀与模块归属一致", func(t *testing.T) { checkPrefix(t, spec, entries) })
	t.Run("序号常量无僵尸", func(t *testing.T) { checkZombieSeqs(t, allSeqs, usedSeqs) })
	t.Run("注释中的码值与实际一致", func(t *testing.T) { checkCommentCodes(t, entries) })
}

func checkFormat(t errorT, spec CatalogSpec, entries []catalogEntry) {
	t.Helper()

	for _, e := range entries {
		if e.code != errs.Code(spec.Project, e.module, e.seq) {
			t.Errorf("%s: 码值 %d 与 (AA,BB,CC)=(%d,%d,%d) 不一致",
				e.name, e.code, spec.Project, e.module, e.seq)
		}
		if aa := e.code / 10000; aa != spec.Project {
			t.Errorf("%s: AA=%d，%s 服务必须为 %d", e.name, aa, spec.Service, spec.Project)
		}
		if e.module < 1 || e.module > 98 {
			t.Errorf("%s: BB=%d 越界（业务模块应为 1..98，99 保留给系统通用错误）", e.name, e.module)
		}
		if e.seq < 1 || e.seq > 99 {
			t.Errorf("%s: CC=%d 越界（序号应为 1..99）", e.name, e.seq)
		}
	}
}

func checkUnique(t errorT, entries []catalogEntry) {
	t.Helper()

	byCode := make(map[int]string, len(entries))
	byMsg := make(map[string]string, len(entries))
	for _, e := range entries {
		if prev, ok := byCode[e.code]; ok {
			t.Errorf("码值 %d 重复：%s 与 %s", e.code, prev, e.name)
		}
		byCode[e.code] = e.name

		if e.msg == "" {
			t.Errorf("%s: 错误文案为空", e.name)
		}
		if prev, ok := byMsg[e.msg]; ok {
			t.Errorf("文案 %q 重复：%s 与 %s（前端无法区分场景）", e.msg, prev, e.name)
		}
		byMsg[e.msg] = e.name
	}
}

var ctorStatus = map[string]int{
	"InvalidArgument": http.StatusBadRequest,
	"Unauthenticated": http.StatusUnauthorized,
	"Forbidden":       http.StatusForbidden,
	"NotFound":        http.StatusNotFound,
	"Conflict":        http.StatusConflict,
	"TooManyRequests": http.StatusTooManyRequests,
	"Internal":        http.StatusInternalServerError,
}

func checkStatus(t errorT, spec CatalogSpec, entries []catalogEntry) {
	t.Helper()

	for _, e := range entries {
		if _, ok := ctorStatus[e.ctor]; !ok && e.ctor != "NewWithStatus" {
			t.Errorf("%s(%d): 未使用类别构造函数声明 HTTP 状态（%q）", e.name, e.code, e.ctor)
			continue
		}
		if e.ctor == "NewWithStatus" && e.status == 0 {
			t.Errorf("%s(%d): NewWithStatus 的首参必须是 http.StatusXxx 或状态码字面量", e.name, e.code)
			continue
		}
		status := e.status
		if want, ok := ctorStatus[e.ctor]; ok {
			status = want
		}
		if status < 400 || status > 599 {
			t.Errorf("%s(%d): 业务错误的状态必须是 4xx/5xx（当前 %d），2xx/3xx 会被前端当成功处理", e.name, e.code, status)
			continue
		}
		if want, ok := spec.StatusOverrides[e.name]; ok && want != e.status && want != ctorStatus[e.ctor] {
			t.Errorf("%s(%d): 源码状态 %d 与 StatusOverrides 登记的 %d 不一致", e.name, e.code, e.status, want)
		}
		if want := expectedCtor(e.name); want != "" && e.ctor != want {
			t.Errorf("%s(%d): 命名约定要求 %s（实际用了 %s）", e.name, e.code, want, e.ctor)
		}
	}
}

func expectedCtor(name string) string {
	rest := strings.TrimPrefix(name, "Err")

	switch {
	case strings.HasSuffix(rest, "NotFound"):
		return "NotFound"
	case strings.HasSuffix(rest, "Exists"), strings.HasSuffix(rest, "Exist"),
		strings.HasSuffix(rest, "InUse"), strings.HasSuffix(rest, "HasChildren"),
		strings.HasSuffix(rest, "HasDetails"), strings.HasSuffix(rest, "VersionConflict"):
		return "Conflict"
	case strings.HasSuffix(rest, "Protected"), strings.HasSuffix(rest, "Disabled"),
		strings.HasSuffix(rest, "Expired"), strings.HasSuffix(rest, "Forbidden"):
		return "Forbidden"
	}

	return ""
}

func checkPrefix(t errorT, spec CatalogSpec, entries []catalogEntry) {
	t.Helper()

	for _, e := range entries {
		prefix, ok := longestPrefix(e.name, spec.PrefixModules)
		if !ok {
			t.Errorf("%s: 前缀未登记到 PrefixModules，请在测试中显式登记其模块归属", e.name)
			continue
		}
		if want := spec.PrefixModules[prefix]; e.module != want {
			t.Errorf("%s: 用了 Module %d，但前缀 %q 属于 Module %d", e.name, e.module, prefix, want)
		}
	}
}

func checkZombieSeqs(t errorT, allSeqs map[string]bool, usedSeqs map[string]int) {
	t.Helper()

	var dead []string
	for name := range allSeqs {
		if usedSeqs[name] == 0 {
			dead = append(dead, name)
		}
	}
	sort.Strings(dead)
	if len(dead) > 0 {
		t.Errorf("以下序号常量未被任何错误使用（删除或补全对应错误）：%v", dead)
	}
}

func checkCommentCodes(t errorT, entries []catalogEntry) {
	t.Helper()

	for _, e := range entries {
		m := codeInComment.FindStringSubmatch(e.doc)
		if len(m) != 2 {
			continue
		}
		declared, err := strconv.Atoi(m[1])
		if err != nil {
			t.Errorf("%s: 注释码值解析失败 %q", e.name, m[1])
			continue
		}
		if declared != e.code {
			t.Errorf("%s: 注释写的是 %d，实际码值是 %d（码值必须与注释同步）", e.name, declared, e.code)
		}
	}
}

func parseCatalog(t errorT, cs CatalogSpec) (entries []catalogEntry, allSeqs map[string]bool, usedSeqs map[string]int) {
	t.Helper()

	path := cs.sourcePath()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("解析 %s 失败: %v", path, err)
	}

	allSeqs = make(map[string]bool)
	usedSeqs = make(map[string]int)
	seqValues := make(map[string]int)
	moduleValues := make(map[string]int)

	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}

		switch gd.Tok {
		case token.CONST:
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					v, ok := intLiteral(vs.Values[i])
					if !ok {
						continue
					}
					if isSeqName(n.Name) {
						allSeqs[n.Name] = true
						seqValues[n.Name] = v
					}
					if isModuleName(n.Name) {
						moduleValues[n.Name] = v
					}
				}
			}

		case token.VAR:
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, v := range vs.Values {
					call, ok := v.(*ast.CallExpr)
					if !ok || !isErrxCall(call) {
						continue
					}

					moduleName, seqName, msg, ctor, status := parseErrxCall(call)
					if moduleName == "" || seqName == "" {
						continue
					}

					module, ok := moduleValues[moduleName]
					if !ok {
						t.Errorf("%s: 无法识别模块常量 %s", vs.Names[i].Name, moduleName)
						continue
					}
					seq, ok := seqValues[seqName]
					if !ok {
						t.Errorf("%s: 序号常量 %s 未在 const 块中定义", vs.Names[i].Name, seqName)
						continue
					}
					usedSeqs[seqName]++

					entries = append(entries, catalogEntry{
						name:   vs.Names[i].Name,
						module: module,
						seq:    seq,
						msg:    msg,
						code:   errs.Code(cs.Project, module, seq),
						doc:    commentOf(gd, vs),
						ctor:   ctor,
						status: status,
					})
				}
			}
		}
	}

	return entries, allSeqs, usedSeqs
}

func isSeqName(name string) bool {
	return len(name) > 3 && name[:3] == "seq"
}

func isModuleName(name string) bool {
	return len(name) > 6 && name[:6] == "Module"
}

func isErrxCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "errs" {
		return false
	}
	if sel.Sel.Name == "NewWithStatus" {
		return true
	}

	_, ok = ctorStatus[sel.Sel.Name]

	return ok
}

func parseErrxCall(call *ast.CallExpr) (moduleName, seqName, msg, ctor string, status int) {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		ctor = sel.Sel.Name
		if ctor == "NewWithStatus" && len(call.Args) > 0 {
			status = statusOf(call.Args[0])
		}
	}

	for _, arg := range call.Args {
		if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if v, err := strconv.Unquote(lit.Value); err == nil {
				msg = v
			}
			continue
		}

		inner, ok := arg.(*ast.CallExpr)
		if !ok || len(inner.Args) != 2 {
			continue
		}
		if fn, ok := inner.Fun.(*ast.Ident); !ok || fn.Name != "code" {
			continue
		}
		m, ok1 := inner.Args[0].(*ast.Ident)
		s, ok2 := inner.Args[1].(*ast.Ident)
		if ok1 && ok2 {
			moduleName, seqName = m.Name, s.Name
		}
	}

	return moduleName, seqName, msg, ctor, status
}

func statusOf(expr ast.Expr) int {
	if lit, ok := expr.(*ast.BasicLit); ok && lit.Kind == token.INT {
		if v, err := strconv.Atoi(lit.Value); err == nil {
			return v
		}
	}
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return 0
	}

	return httpStatusByName[sel.Sel.Name]
}

var httpStatusByName = map[string]int{
	"StatusOK":                  http.StatusOK,
	"StatusBadRequest":          http.StatusBadRequest,
	"StatusUnauthorized":        http.StatusUnauthorized,
	"StatusForbidden":           http.StatusForbidden,
	"StatusNotFound":            http.StatusNotFound,
	"StatusConflict":            http.StatusConflict,
	"StatusTooManyRequests":     http.StatusTooManyRequests,
	"StatusInternalServerError": http.StatusInternalServerError,
	"StatusServiceUnavailable":  http.StatusServiceUnavailable,
}

func commentOf(gd *ast.GenDecl, vs *ast.ValueSpec) string {
	if vs.Doc != nil {
		return vs.Doc.Text()
	}
	if gd.Doc != nil {
		return gd.Doc.Text()
	}

	return ""
}

func intLiteral(expr ast.Expr) (int, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}

	v, err := strconv.ParseInt(lit.Value, 0, 64)
	if err != nil {
		return 0, false
	}

	return int(v), true
}

func longestPrefix(name string, table map[string]int) (string, bool) {
	rest := name[len("Err"):]

	var best string
	for prefix := range table {
		if len(prefix) > len(best) && len(rest) >= len(prefix) && rest[:len(prefix)] == prefix {
			best = prefix
		}
	}

	return best, best != ""
}

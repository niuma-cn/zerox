package errtest

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type tSink struct {
	problems []string
	fatal    bool
}

func (s *tSink) Helper() {}

func (s *tSink) Errorf(format string, args ...any) {
	s.problems = append(s.problems, fmt.Sprintf(format, args...))
}

func (s *tSink) Fatalf(format string, args ...any) {
	s.fatal = true
	s.Errorf(format, args...)
}

func writeFixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "xerr.go")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("写入 fixture 失败: %v", err)
	}

	return path
}

const goodFixture = `package xerr

import "github.com/niuma-cn/zerox/errs"

const Project = 10

// 模块/功能域标识（BB）。
const (
	ModuleGood = 1
	ModuleOdd  = 2
)

// code 拼装错误码。
func code(module, seq int) int { return errs.Code(Project, module, seq) }

// 错误序号（CC）。
const (
	seqGoodAlpha = 1
	seqGoodBeta  = 2
	seqOddOne    = 1
)

// 业务错误。
var (
	// ErrGoodAlpha 正常错误甲（100101）。
	ErrGoodAlpha = errs.InvalidArgument(code(ModuleGood, seqGoodAlpha), "正常错误甲")
	// ErrGoodBeta 正常错误乙（100102）。
	ErrGoodBeta = errs.InvalidArgument(code(ModuleGood, seqGoodBeta), "正常错误乙")
	// ErrOddOne 奇偶错误（100201）。
	ErrOddOne = errs.InvalidArgument(code(ModuleOdd, seqOddOne), "奇偶错误")
)
`

func goodSpec(path string) CatalogSpec {
	return CatalogSpec{
		Service:       "fixture",
		Project:       10,
		PrefixModules: map[string]int{"Good": 1, "Odd": 2},
		SourcePath:    path,
	}
}

func parseGood(t *testing.T, path string) (entries []catalogEntry, allSeqs map[string]bool, usedSeqs map[string]int) {
	t.Helper()
	sink := &tSink{}
	entries, allSeqs, usedSeqs = parseCatalog(sink, goodSpec(path))
	if sink.fatal || len(sink.problems) > 0 {
		t.Fatalf("合规 fixture 解析不应报错：%v", sink.problems)
	}

	return entries, allSeqs, usedSeqs
}

func TestParseRejectsBrokenSource(t *testing.T) {
	sink := &tSink{}
	parseCatalog(sink, CatalogSpec{SourcePath: writeFixture(t, "不是 Go 源码")})
	if !sink.fatal {
		t.Error("非法源码应导致解析 Fatal")
	}
}

func TestParseReportsUnresolvableModule(t *testing.T) {
	ghost := `package xerr

import "github.com/niuma-cn/zerox/errs"

const DomainGhost = 3 // 非 Module 前缀，不在解析范围内

func code(module, seq int) int { return errs.Code(10, module, seq) }

const seqGhost = 1

var (
	// ErrGhost 幽灵模块。
	ErrGhost = errs.InvalidArgument(code(DomainGhost, seqGhost), "幽灵模块")
)
`
	sink := &tSink{}
	entries, _, _ := parseCatalog(sink, CatalogSpec{Service: "fixture", Project: 10, SourcePath: writeFixture(t, ghost)})
	if len(sink.problems) == 0 || !strings.Contains(strings.Join(sink.problems, "\n"), "无法识别模块常量 DomainGhost") {
		t.Errorf("未识别模块常量应报红，实际：%v", sink.problems)
	}
	if len(entries) != 0 {
		t.Errorf("无法解析的条目不应进入目录，实际 %d 条", len(entries))
	}
}

func TestParseYieldsZeroEntriesForEmptyCatalog(t *testing.T) {
	empty := `package xerr

import "github.com/niuma-cn/zerox/errs"

const ModuleEmpty = 1

func code(module, seq int) int { return errs.Code(10, module, seq) }

const seqEmpty = 1
`
	entries, _, _ := parseGood(t, writeFixture(t, empty))
	if len(entries) != 0 {
		t.Errorf("无 var 定义的目录应解析出 0 条，实际 %d 条", len(entries))
	}
}

func TestCatalogHappyFixture(t *testing.T) {
	Catalog(t, goodSpec(writeFixture(t, goodFixture)))
}

func TestCheckFormatRedOnModuleOutOfRange(t *testing.T) {
	out := `package xerr

import "github.com/niuma-cn/zerox/errs"

const ModuleOut = 99

func code(module, seq int) int { return errs.Code(10, module, seq) }

const seqOut = 1

var (
	// ErrOut 越界模块。
	ErrOut = errs.InvalidArgument(code(ModuleOut, seqOut), "越界模块")
)
`
	entries, _, _ := parseGood(t, writeFixture(t, out))
	if len(entries) != 1 {
		t.Fatalf("fixture 应解析出 1 条错误，实际 %d 条", len(entries))
	}

	sink := &tSink{}
	checkFormat(sink, CatalogSpec{Service: "fixture", Project: 10}, entries)
	if len(sink.problems) == 0 || !strings.Contains(strings.Join(sink.problems, "\n"), "BB=99 越界") {
		t.Errorf("BB 越界应让「码值与三段的格式」红，实际：%v", sink.problems)
	}
}

func TestCheckUniqueRedOnDuplicateMsg(t *testing.T) {
	dup := `package xerr

import "github.com/niuma-cn/zerox/errs"

const ModuleDup = 1

func code(module, seq int) int { return errs.Code(10, module, seq) }

const (
	seqDupA = 1
	seqDupB = 2
)

var (
	// ErrDupA 重复文案甲。
	ErrDupA = errs.InvalidArgument(code(ModuleDup, seqDupA), "同一句话")
	// ErrDupB 重复文案乙。
	ErrDupB = errs.InvalidArgument(code(ModuleDup, seqDupB), "同一句话")
)
`
	entries, _, _ := parseGood(t, writeFixture(t, dup))
	if len(entries) != 2 {
		t.Fatalf("fixture 应解析出 2 条错误，实际 %d 条", len(entries))
	}

	sink := &tSink{}
	checkUnique(sink, entries)
	if len(sink.problems) == 0 || !strings.Contains(strings.Join(sink.problems, "\n"), "文案 \"同一句话\" 重复") {
		t.Errorf("文案重复应让「码值与文案唯一」红，实际：%v", sink.problems)
	}
}

func TestCheckStatusRequiresExplicitCategory(t *testing.T) {
	fixture := `package xerr

import (
	"net/http"

	"github.com/niuma-cn/zerox/errs"
)

func code(module, seq int) int { return errs.Code(10, module, seq) }

const (
	ModuleA = 1
	ModuleB = 2
)

const (
	seqNotDeclared = 1
	seqConflict    = 2
)

var (
	// ErrAlpha 未声明类别（109901 之外的隐式状态已取消）（100101）。
	ErrAlpha = errs.NewWithStatus(http.StatusOK, code(ModuleA, seqNotDeclared), "旧写法")
	// ErrBetaNotFound 名字说不存在却声明成冲突（100202）。
	ErrBetaNotFound = errs.Conflict(code(ModuleB, seqConflict), "不存在的资源")
)
`
	entries, _, _ := parseCatalog(&tSink{}, CatalogSpec{Service: "fixture", Project: 10, SourcePath: writeFixture(t, fixture)})
	if len(entries) != 2 {
		t.Fatalf("fixture 应解析出 2 条错误，实际 %d 条", len(entries))
	}

	sink := &tSink{}
	checkStatus(sink, CatalogSpec{Service: "fixture", Project: 10}, entries)
	joined := strings.Join(sink.problems, "\n")
	if !strings.Contains(joined, "StatusOverrides 登记的") && !strings.Contains(joined, "命名约定要求 NotFound") {
		t.Errorf("类别与命名不符应红，实际：%v", sink.problems)
	}

	if !strings.Contains(joined, "ErrBetaNotFound") {
		t.Errorf("ErrBetaNotFound 的类别错误应被指出，实际：%v", sink.problems)
	}

	good, _, _ := parseGood(t, writeFixture(t, goodFixture))
	sink = &tSink{}
	checkStatus(sink, goodSpec(""), good)
	if len(sink.problems) != 0 {
		t.Errorf("合规 fixture 不应报红，实际：%v", sink.problems)
	}

	reg, _, _ := parseCatalog(&tSink{}, CatalogSpec{Service: "fixture", Project: 10, SourcePath: writeFixture(t, fixture)})
	sink = &tSink{}
	checkStatus(sink, CatalogSpec{
		Service:         "fixture",
		Project:         10,
		StatusOverrides: map[string]int{"ErrAlpha": http.StatusConflict},
	}, reg)
	if !strings.Contains(strings.Join(sink.problems, "\n"), "ErrAlpha") {
		t.Errorf("登记值与源码状态不符应红，实际：%v", sink.problems)
	}
}

func TestCheckPrefixRedOnUnregisteredOrMismatched(t *testing.T) {
	entries, _, _ := parseGood(t, writeFixture(t, goodFixture))
	if len(entries) != 3 {
		t.Fatalf("good fixture 应解析出 3 条错误，实际 %d 条", len(entries))
	}

	incomplete := goodSpec("")
	incomplete.PrefixModules = map[string]int{"Good": 1}
	sink := &tSink{}
	checkPrefix(sink, incomplete, entries)
	if len(sink.problems) == 0 || !strings.Contains(strings.Join(sink.problems, "\n"), "ErrOddOne: 前缀未登记") {
		t.Errorf("前缀未登记应让「命名前缀与模块归属一致」红，实际：%v", sink.problems)
	}

	mismatched := goodSpec("")
	mismatched.PrefixModules = map[string]int{"Good": 1, "Odd": 3}
	sink = &tSink{}
	checkPrefix(sink, mismatched, entries)
	if len(sink.problems) == 0 || !strings.Contains(strings.Join(sink.problems, "\n"), "属于 Module 3") {
		t.Errorf("前缀登记错模块应红，实际：%v", sink.problems)
	}

	sink = &tSink{}
	checkPrefix(sink, goodSpec(""), entries)
	if len(sink.problems) != 0 {
		t.Errorf("合规前缀表不应报红，实际：%v", sink.problems)
	}
}

func TestCheckZombieSeqsRedOnUnusedSeq(t *testing.T) {
	zombie := `package xerr

import "github.com/niuma-cn/zerox/errs"

const ModuleZ = 1

func code(module, seq int) int { return errs.Code(10, module, seq) }

const (
	seqUsed = 1
	seqDead = 2
)

var (
	// ErrUsed 使用者（100101）。
	ErrUsed = errs.InvalidArgument(code(ModuleZ, seqUsed), "使用者")
)
`
	_, allSeqs, usedSeqs := parseGood(t, writeFixture(t, zombie))

	sink := &tSink{}
	checkZombieSeqs(sink, allSeqs, usedSeqs)
	if len(sink.problems) == 0 || !strings.Contains(strings.Join(sink.problems, "\n"), "seqDead") {
		t.Errorf("僵尸序号应让「序号常量无僵尸」红，实际：%v", sink.problems)
	}
}

func TestCheckCommentCodesRedOnDriftedComment(t *testing.T) {
	drift := `package xerr

import "github.com/niuma-cn/zerox/errs"

const ModuleC = 1

func code(module, seq int) int { return errs.Code(10, module, seq) }

const seqC = 1

var (
	// ErrCmt 注释漂移（999999）。
	ErrCmt = errs.InvalidArgument(code(ModuleC, seqC), "注释漂移")
)
`
	entries, _, _ := parseGood(t, writeFixture(t, drift))
	if len(entries) != 1 {
		t.Fatalf("fixture 应解析出 1 条错误，实际 %d 条", len(entries))
	}

	sink := &tSink{}
	checkCommentCodes(sink, entries)
	if len(sink.problems) == 0 || !strings.Contains(strings.Join(sink.problems, "\n"), "注释写的是 999999") {
		t.Errorf("注释码值漂移应让「注释中的码值与实际一致」红，实际：%v", sink.problems)
	}
}

package testcmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var binary string

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestMain(m *testing.M) {
	root := repoRoot()
	binary = filepath.Join(root, "bin", "wisp")
	build := exec.Command("go", "build", "-o", binary, "./cmd/main")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build failed: %v\n%s", err, out)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		target := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, project string, args ...string) (string, int) {
	t.Helper()
	dir := t.TempDir()
	copyTree(t, filepath.Join(repoRoot(), "tests", "testcmd", "projects", project), dir)
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return string(out), code
}

func expect(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
}

func refuse(t *testing.T, out string, unwanted ...string) {
	t.Helper()
	for _, bad := range unwanted {
		if strings.Contains(out, bad) {
			t.Errorf("the output has %q:\n%s", bad, out)
		}
	}
}

func TestRunsEveryTest(t *testing.T) {
	out, code := run(t, "basic", "test", "--report")
	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	expect(t, out,
		"Running 5 tests",
		"ok    calc.test  an internal function is visible to the file next to it",
		"ok    calc  add works in the file itself",
		"ok    tests/blackbox  public api from another folder",
		"FAIL  calc.test  failsWithError",
		"FAIL  calc.test  an index out of range aborts",
		"exit status 4",
		"error[std/errors.Kind]: Kind.Invalid",
		"panic: index out of range",
		"calc.test.wsp:20:3",
		"Failed:",
		"Test result: FAILED. 3 passed, 2 failed",
	)
	refuse(t, out, ".wisp-test-main")
}

func TestTestingHelpers(t *testing.T) {
	out, code := run(t, "testing_helpers", "test")
	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	expect(t, out,
		"Running 7 tests",
		"ok    h.test  expectEqual of numbers, booleans and strings",
		"ok    h.test  expectEqualSlices",
		"ok    h.test  expectNull and expectNotNull",
		"ok    h.test  expectApprox uses the tolerance",
		"expected 4, got 5",
		"slices differ at item 1: expected 2, got 9",
		"unexpected error: gone",
		"Test result: FAILED. 4 passed, 3 failed",
	)
}

func TestFilterByName(t *testing.T) {
	out, code := run(t, "basic", "test", "--report", "--run", "internal")
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	expect(t, out, "Running 1 test", "an internal function is visible", "Test result: ok. 1 passed, 0 failed")
	refuse(t, out, "failsWithError", "blackbox")
}

func TestFilterByPath(t *testing.T) {
	out, code := run(t, "basic", "test", "--report", "tests")
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	expect(t, out, "Running 1 test", "tests/blackbox  public api from another folder")
	refuse(t, out, "calc.test")

	out, code = run(t, "basic", "test", "--report", "calc.wsp")
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	expect(t, out, "Running 1 test", "calc  add works in the file itself")
}

func TestUnknownPathPointsToRun(t *testing.T) {
	out, code := run(t, "basic", "test", "nothing")
	if code == 0 {
		t.Errorf("exit code 0, want a failure")
	}
	expect(t, out, "not a file or folder of the project", "--run nothing")
}

func TestListDoesNotRun(t *testing.T) {
	out, code := run(t, "basic", "test", "--list")
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	expect(t, out, "calc.test  failsWithError  ", "calc  add works in the file itself  ", "tests/blackbox  public api from another folder  ")
	refuse(t, out, "Running", "Test result")
}

func TestNoTests(t *testing.T) {
	out, code := run(t, "empty", "test")
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	expect(t, out, "There are no tests")
}

func TestNoMatch(t *testing.T) {
	out, code := run(t, "basic", "test", "--run", "zzzz")
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	expect(t, out, "No test matches")
}

func TestTimeout(t *testing.T) {
	out, code := run(t, "hang", "test", "--report", "--timeout", "1s")
	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	expect(t, out, "FAIL  hang.test  never ends", "timed out after 1s", "ok    hang.test  ends at once", "1 passed, 1 failed")
}

func TestShowOutput(t *testing.T) {
	out, _ := run(t, "basic", "test", "--report", "--run", "internal", "--show-output")
	expect(t, out, "ok    calc.test  an internal function")
}

func TestOrdinaryBuildLeavesTestsOut(t *testing.T) {
	out, code := run(t, "withmain", "run")
	if code != 0 {
		t.Errorf("a broken test file stopped the build (exit %d):\n%s", code, out)
	}
	expect(t, out, "4")

	out, code = run(t, "withmain", "check")
	if code == 0 {
		t.Errorf("check ignored a broken test file:\n%s", out)
	}
	expect(t, out, "calc.test.wsp")
}

func TestBrokenTestFileIsReportedOnce(t *testing.T) {
	out, code := run(t, "withmain", "test")
	if code == 0 {
		t.Errorf("exit code 0, want a failure")
	}
	expect(t, out, "calc.test.wsp")
	refuse(t, out, ".wisp-test-main", "has errors")
}

func TestOnlyWhatTheTestsNeedIsAnalysed(t *testing.T) {
	out, code := run(t, "basic", "test", "tests")
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	refuse(t, out, "noisy", "never used", "warning")

	out, _ = run(t, "basic", "test", "noisy")
	expect(t, out, "No test matches")
	refuse(t, out, "noisy", "warning")
}

func TestTestingModule(t *testing.T) {
	out, code := run(t, "testing", "test", "--report")
	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	expect(t, out,
		"ok    t.test  expect passes",
		"ok    t.test  expectKind",
		"ok    t.test  expectApprox and strings",
		"ok    t.test  freed memory is fine",
		"FAIL  t.test  expect fails with a message",
		"expected 4, got 5",
		"--> t.test.wsp:15:3",
		"strings differ at byte 6",
		`want: "hello world"`,
		"expected 1, got 2: the difference 1 is more than 0.5",
		"FAIL  t.test  a leak is a failure",
		"leak: 1 blocks, 64 bytes",
		"memory leaked",
		"skip  t.test  skipped on purpose",
		"not for this system",
		"ok    t.test  aborts as expected",
		"stopped the program, as expected",
		"FAIL  t.test  should abort but returns",
		"was expected to stop the program, and returned",
		"FAIL  t.test  aborts with other text",
		`what it printed lacks "boom"`,
		"Test result: FAILED. 5 passed, 6 failed, 1 skipped",
	)
}

func TestGenericCodeInTests(t *testing.T) {
	out, code := run(t, "generics", "test", "--report")
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	expect(t, out, "ok    box.test  an instance of a generic struct and of a generic function", "ok    box.test  an abort inside code that uses an instance", "2 passed")
}

func TestGenericTestIsRejected(t *testing.T) {
	out, code := run(t, "genericbad", "test")
	if code == 0 {
		t.Fatalf("a generic test was accepted:\n%s", out)
	}
	expect(t, out, "a test cannot be generic")
}

func TestShortLines(t *testing.T) {
	out, code := run(t, "basic", "test")
	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	expect(t, out,
		"Running 5 tests",
		"ok    calc  add works in the file itself",
		"ok    tests/blackbox  public api from another folder",
		"FAIL  calc.test  failsWithError\n",
		"panic: index out of range",
		"Test result: FAILED. 3 passed, 2 failed",
	)
	refuse(t, out, "Failed:", "ok    calc  add works in the file itself  ")
	if strings.Count(out, "FAIL  calc.test  failsWithError") != 2 {
		t.Errorf("a failure is listed once and explained once:\n%s", out)
	}
}

func TestQuietPrintsDots(t *testing.T) {
	out, code := run(t, "basic", "test", "-q")
	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	expect(t, out, "Running 5 tests", "FAIL  calc.test  failsWithError", "panic: index out of range", "Test result: FAILED. 3 passed, 2 failed")
	refuse(t, out, "Failed:", "ok    calc  add works in the file itself")
}

func TestTestOfAnotherTargetIsLeftOut(t *testing.T) {
	out, code := run(t, "othertarget", "test", "--os", "linux")
	if code != 0 {
		t.Errorf("exit code %d, want 0\n%s", code, out)
	}
	expect(t, out, "Running 2 tests", "Test result: ok. 2 passed, 0 failed, 1 left out for other targets")
	refuse(t, out, "onlyWindows")
}

func TestTestsInTheMainFileOfTheRoot(t *testing.T) {
	out, code := run(t, "roottest", "test")
	if code != 0 {
		t.Fatalf("exit code %d, want 0:\n%s", code, out)
	}
	expect(t, out, "a test in the main file", "a test in a folder", "standalone file", "sibling in the tools folder", "4 passed")
	refuse(t, out, "one of the files of the module")
}

func TestSeveralProgramsAndAnExport(t *testing.T) {
	out, code := run(t, "multiprogram", "build")
	if code != 0 {
		t.Fatalf("exit code %d, want 0:\n%s", code, out)
	}
	expect(t, out, "-> out/linux/app", "-> out/linux/mytools", "-> out/linux/exported.a")

	out, code = run(t, "multiprogram", "run")
	if code != 0 {
		t.Fatalf("exit code %d, want 0:\n%s", code, out)
	}
	expect(t, out, "app 1.0 on linux")

	out, code = run(t, "multiprogram", "run", "tools")
	if code != 0 {
		t.Fatalf("exit code %d, want 0:\n%s", code, out)
	}
	expect(t, out, "hello from the tools (core 1.0)")
}

func TestFailedInterfaceCastSaysWhatItHolds(t *testing.T) {
	out, code := run(t, "ifacecast", "test")
	if code != 1 {
		t.Errorf("exit code %d, want 1:\n%s", code, out)
	}
	expect(t, out, "this Shape does not hold a *Square", "ok    cast.test  the right type passes", "1 passed, 1 failed")
	refuse(t, out, "unwrapped null")
}

func TestHintWhenAVariadicIsPassedOnWithoutTheDots(t *testing.T) {
	out, code := run(t, "variadicbad", "build")
	if code == 0 {
		t.Fatalf("a variadic passed on without the dots was accepted:\n%s", out)
	}
	expect(t, out, "add the dots after it: args...", "an any cannot have its address taken")
	if strings.Contains(out, "args[0]") {
		t.Fatalf("passing one value of the variadic was refused:\n%s", out)
	}
}

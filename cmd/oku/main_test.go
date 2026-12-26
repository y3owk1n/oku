package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func buildOku(t *testing.T, dir string) string {
	t.Helper()

	binary := filepath.Join(dir, "oku")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build oku: %v\n%s", err, out)
	}

	return binary
}

func TestB429AShimFileBesideOkuRunsNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a Windows profile's shims are copies of oku, which live-windows.ps1 covers")
	}

	dir := t.TempDir()
	binary := buildOku(t, dir)

	// Outside Windows a copy under another name runs no shim either, which the
	// copy named tool checks. live-windows.ps1 checks oku under its own name.
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "tool"), data, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"oku", "tool"} {
		// Someone who can write beside the binary drops a spec that names
		// another program.
		spec := []byte("path = /bin/echo\narg = hijacked\n")
		if err := os.WriteFile(filepath.Join(dir, name+".shim"), spec, 0o644); err != nil {
			t.Fatal(err)
		}

		out, err := exec.Command(filepath.Join(dir, name), "--version").CombinedOutput()
		if err != nil || strings.Contains(string(out), "hijacked") || !strings.Contains(string(out), "oku version") {
			t.Fatalf("%s --version ran the spec beside it: %v\n%s", name, err, out)
		}
	}
}

func TestB645InsideAnotherMacOSSandboxOkuStillInstalls(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS refuses a sandbox inside another one")
	}

	dir := t.TempDir()
	binary := buildOku(t, dir)

	// The store is read-only, and the test removes dir at the end.
	t.Cleanup(func() { _ = exec.Command("/bin/chmod", "-R", "u+w", dir).Run() })

	root, pkg := filepath.Join(dir, "root"), filepath.Join(dir, "tool.pkg")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "tool"), []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if out, err := exec.Command("/usr/bin/pkgbuild", "--quiet", "--root", root,
		"--identifier", "test.oku.tool", "--version", "1", pkg).CombinedOutput(); err != nil {
		t.Fatalf("build the package: %v\n%s", err, out)
	}

	data, err := os.ReadFile(pkg)
	if err != nil {
		t.Fatal(err)
	}

	const head = "[package]\nname = %q\ndescription = \"a tool\"\n[version]\nvalue = \"1.0.0\"\n"

	for name, rest := range map[string]string{
		"unpacked": fmt.Sprintf("[[artifact]]\nos = \"macos\"\nurl = %q\nsha256 = \"%x\"\nbin = [\"Payload/tool\"]\n",
			"file://"+pkg, sha256.Sum256(data)),
		"built": "[build]\n[[build.step]]\nrun = \"touch built && chmod +x built\"\n" +
			"[[build.step]]\ninstall = { bin = [\"built\"] }\n",
	} {
		file := filepath.Join(dir, name+".toml")
		if err := os.WriteFile(file, []byte(fmt.Sprintf(head, name)+rest), 0o644); err != nil {
			t.Fatal(err)
		}

		cmd := exec.Command("/usr/bin/sandbox-exec", "-p", "(version 1)(allow default)", binary, "add", file, "--yes")

		// oku would add the package to the project of the working directory.
		cmd.Dir = dir
		cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir}
		for _, kind := range []string{"CONFIG", "DATA", "CACHE", "STATE"} {
			cmd.Env = append(cmd.Env, "XDG_"+kind+"_HOME="+filepath.Join(dir, strings.ToLower(kind)))
		}

		out, err := cmd.CombinedOutput()
		if err != nil || strings.Contains(string(out), "without the sandbox") != (name == "built") {
			t.Errorf("oku add %s: %v\n%s", name, err, out)
		}
	}
}

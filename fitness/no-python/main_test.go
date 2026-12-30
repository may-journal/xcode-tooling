package main

import (
	"cmp"
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

const (
	runsIt = ": this command runs Python; write it in Swift or Go"
	good   = `#!/bin/sh
# python3 build.py
echo "python3 is not here"; echo 'a; python3 b'
command -v python3 || which python
brew install python3
rm -rf ./python build.python
if [ "$1" = python ]; then python_like; fi
case $1 in
python3) echo one ;;
py | python) echo two ;;
esac
[[ $1 =~ ^(python|pip)$ ]] && echo three # python3 x
cat <<EOF2
python3 x
EOF2
kind=python
echo "$kind" >python
`
)

func shell(body string) map[string]string { return map[string]string{"a.sh": body} }

func workflow(body string) map[string]string {
	return map[string]string{".github/workflows/a.yml": body}
}

func Test0025_4(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "a script that only talks about it", Files: map[string]string{"a.sh": good, "hook": good, "a.md": "python3 x", "a.go": "// #!/usr/bin/python"}},
		{Name: "each kind of file", Files: map[string]string{"a.py": "", "b.PYI": "", "bin/c": "#!/usr/bin/env python3\n", "d": "#! /usr/bin/python -u"}, Want: []string{
			"a.py: this is a Python file; write it in Swift or Go", "b.PYI: this is a Python file; write it in Swift or Go",
			"bin/c:1: Python runs this file; write it in Swift or Go", "d:1: Python runs this file; write it in Swift or Go",
		}},
	})
}

// commands are shell scripts that run Python once, on the second line unless overLines says.
var commands = map[string]string{
	"a plain command":     "true\npython3 x.py",
	"a full path":         "true\n/usr/bin/python3.12 x",
	"after a list":        "true\nfalse || true && python x",
	"in a pipe":           "true\ncat a | python3",
	"in a condition":      "true\nif ! python3 -c ''; then :; fi",
	"in a substitution":   "true\necho \"a $(python3 x) b\"",
	"in old quotes":       "true\na=`python3 x`",
	"with settings":       "true\nA=1 B='2 3' env -u C D=4 python3 x",
	"behind starters":     "true\nexec xcrun --sdk macosx python3 x",
	"behind sudo":         "true\nsudo -n python3 x",
	"under a name":        "true\nexec -a job python3 x",
	"with a clock":        "true\ntime -p python3 x",
	"for each file":       "true\nfind . -name x -exec python3 {} +",
	"through xargs":       "true\nls | xargs -0 -n 1 python3",
	"in another shell":    "true\nbash -euc 'cd a; python3 x'",
	"in a variable":       "PY=python3\n\"$PY\" x",
	"in a default":        "true\n${PYTHON:-python3} x",
	"in a loop":           "for p in python3 python\ndo $p x; done",
	"in quotes":           "true\n\"python3\" x",
	"over two lines":      "true\nsudo \\\npython3 x",
	"in a case":           "case $1 in\na) python3 x ;; esac",
	"after a case":        "a=$(case $1 in b) echo;; esac)\npython3 x",
	"in a function":       "go() {\npython3 x; }",
	"in a subshell":       "true\n(cd a && python3 x)",
	"in a text":           "cat <<A\n$(python3 x)\nA",
	"in a shell's text":   "bash <<'A'\npython3 x\nA",
	"after a text":        "cat <<-'A' >b\n\tpython3 x\n\t$(python3 y)\n\tA\npython3 z",
	"the package manager": "true\npip3 install x",
}

var overLines = map[string]string{"over two lines": ":3", "after a text": ":5"}

func Test0025_5(t *testing.T) {
	var cases []kittest.Case
	for name, body := range commands {
		at := cmp.Or(overLines[name], ":2")
		cases = append(cases, kittest.Case{Name: name, Files: shell(body), Want: []string{"a.sh" + at + runsIt}})
	}
	kittest.Table(t, rule, cases)
}

func Test0025_6(t *testing.T) {
	const file = ".github/workflows/a.yml"
	kittest.Table(t, rule, []kittest.Case{
		{Name: "a workflow that only talks about it", Files: workflow("on: push\njobs:\n  a:\n    steps:\n      - name: python3 x\n        run: echo \"${{ 'python3' }}\" # python3\n      - run: |\n          echo 'shell: python'\n      - with:\n          text: |\n            run: python3 x\n        uses: actions/checkout@v5\n")},
		{Name: "steps under a key with a comment or an anchor", Files: workflow("jobs: # every job\n  a: &one\n    steps: &two # all\n      - run: &three python3 x\n"), Want: []string{file + ":4" + runsIt}},
		{Name: "a workflow that runs it", Files: workflow("jobs:\n  a:\n    steps:\n      - run: python3 x\n      - name: b\n        run: |\n          cd a\n\n          python3 y\n        shell: bash\n      - uses: actions/setup-python@v6\n      - shell: python\n        run: print(1)\n      - \"run\": >-\n          true &&\n          python z\n"), Want: []string{
			file + ":4" + runsIt, file + ":9" + runsIt, file + ":11: this step installs Python; write it in Swift or Go",
			file + ":12: Python reads this step; write it in Swift or Go", file + ":16" + runsIt,
		}},
	})
}

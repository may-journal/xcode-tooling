package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

const ending = " turns a string into HTML; set textContent, or build elements with createElement or from a <template>"

func Test0025_1(t *testing.T) {
	good := `// el.innerHTML = "<b>"
		/* document.write("x") */
		el.textContent = "el.innerHTML = '<b>'" + ` + "`document.write(\"${el.innerHTML}\")`" + `
		if (el.innerHTML === '' || /innerHTML = "/.test(el.outerHTML)) { stream.write('<b>') }
		interface Box { innerHTML: string }
		const { innerHTML } = el
		new DOMParser().parseFromString(xml, 'image/svg+xml')
		el.setAttribute('title', 'srcdoc')
		Object.assign(box, { title: 'innerHTML' })
		el.append(document.createElement('b'))`
	kittest.Table(t, rule, []kittest.Case{
		{Name: "calls and brackets that hold nothing", Files: map[string]string{"a.ts": "rows().entries()\nf(g(h()).x", "b.ts": ").x\n(", "c.ts": "f()[", "d.ts": "Object.assign().x()"}},
		{Name: "words in comments, strings and reads", Files: map[string]string{"a.ts": good, "a.html": "<script>a.innerHTML = 1</script>", "b.js": "a.innerHTML = 1"}},
		{Name: "each way to write a property", Files: map[string]string{"a.ts": "el.innerHTML = x\nel!.outerHTML += `<b>${x}</b>`\nel?.['innerHTML'] ??= ''\n(el as HTMLElement)\n  .innerHTML = x\nframe.srcdoc = x\nObject.assign(el, { id: 'a',\n 'innerHTML': x }, { outerHTML })"}, Want: []string{
			"a.ts:1: innerHTML" + ending, "a.ts:2: outerHTML" + ending, "a.ts:3: innerHTML" + ending, "a.ts:5: innerHTML" + ending,
			"a.ts:6: srcdoc" + ending, "a.ts:8: innerHTML" + ending, "a.ts:8: outerHTML" + ending,
		}},
		{Name: "each call", Files: map[string]string{"a.mts": "el.insertAdjacentHTML('beforeend', x)\ndocument.write(x)\nframe.contentDocument!.writeln?.(x)\nrange.createContextualFragment(x)\nel['setHTMLUnsafe'](x)\nnew DOMParser().parseFromString(x, 'text/html')\nframe.setAttribute(\"srcdoc\", x)"}, Want: []string{
			"a.mts:1: insertAdjacentHTML" + ending, "a.mts:2: write" + ending, "a.mts:3: writeln" + ending, "a.mts:4: createContextualFragment" + ending,
			"a.mts:5: setHTMLUnsafe" + ending, "a.mts:6: parseFromString" + ending, "a.mts:7: setAttribute" + ending,
		}},
		{Name: "code inside a template", Files: map[string]string{"a.ts": "log(`\n${(() => { el.innerHTML = '}' })()} el.outerHTML = x`)"}, Want: []string{"a.ts:2: innerHTML" + ending}},
		{Name: "JSX", Files: map[string]string{"a.tsx": "const a = <p title='>'>Don't write el.innerHTML = x {el.innerHTML}</p>\nconst b = <p dangerouslySetInnerHTML={{ __html: x }} />\nel.innerHTML = 'x'"}, Want: []string{
			"a.tsx:2: dangerouslySetInnerHTML" + ending, "a.tsx:3: innerHTML" + ending,
		}},
	})
}

package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

const ending = " sets a style from script; set a class, or a custom property with style.setProperty(\"--name\", value)"

func Test0025_2(t *testing.T) {
	good := `// el.style.color = 'red'
		log("el.style.color = 'red'", ` + "`el.style.cssText = ${el.style.color}`" + `, /style.color = "/)
		el.style.setProperty('--size', x)
		el.style.setProperty(` + "`--size-${i}`" + `, x)
		const NAME = '--size'
		el.style?.setProperty(NAME, x)
		if (el.style.color == 'red') el.style.removeProperty('color')
		el.setAttribute('class', 'style')
		el.removeAttribute('style')
		format.style = 'currency'
		styles.color = 'red'
		const { style: { color } } = el
		map.set('color', 'red')`
	kittest.Table(t, rule, []kittest.Case{
		{Name: "custom properties, reads and words", Files: map[string]string{"a.ts": good}},
		{Name: "calls and brackets that hold nothing", Files: map[string]string{
			"a.ts": "rows().entries()\nf(rows().entries()).x\n((f())()).x()", "b.ts": "f(g(h()).x", "c.ts": ").x\n(", "d.ts": "()).x", "e.ts": "f()[", "f.ts": "(([)).x = (]",
		}},
		{Name: "a style beside empty calls", Files: map[string]string{"a.ts": "(rows()[0].style).top = rows().size()\n((find().style)).top = x"}, Want: []string{
			"a.ts:1: style.top" + ending, "a.ts:2: style.top" + ending,
		}},
		{Name: "each way to write a style", Files: map[string]string{"a.ts": "el.style.color = 'red'\nel.style.cssText += x\nel!.style['color'] = x\nel['style'][name] = x\n(el as HTMLElement)?.style\n  .top = x\n(el.style as any).zoom = 1\nel.style = 'top: 0'"}, Want: []string{
			"a.ts:1: style.color" + ending, "a.ts:2: style.cssText" + ending, "a.ts:3: style.color" + ending, "a.ts:4: style" + ending,
			"a.ts:6: style.top" + ending, "a.ts:7: style.zoom" + ending, "a.ts:8: this string" + ending,
		}},
		{Name: "each call", Files: map[string]string{"a.ts": "el.setAttribute('style', x)\nel.setAttribute(\"STYLE\", x)\nel.style.setProperty('color', x)\nel.style.setProperty(name, x)\nObject.assign(el.style, { top: 0 })\nObject.assign(rows[0].style, more)\nel.attributeStyleMap.set('top', x)"}, Want: []string{
			"a.ts:1: setAttribute" + ending, "a.ts:2: setAttribute" + ending, "a.ts:3: setProperty" + ending, "a.ts:4: setProperty" + ending,
			"a.ts:5: Object.assign" + ending, "a.ts:6: Object.assign" + ending, "a.ts:7: set" + ending,
		}},
		{Name: "a style kept under a name", Files: map[string]string{"a.ts": "const s: CSSStyleDeclaration = find('p').style\ns.top = x", "b.ts": "const { id, style } = el\nstyle.top = x\nother.style.length", "c.ts": "const { style: look } = el\nlook.setProperty('top', x)"}, Want: []string{
			"a.ts:2: style.top" + ending, "b.ts:2: style.top" + ending, "c.ts:2: setProperty" + ending,
		}},
		{Name: "JSX", Files: map[string]string{"a.tsx": "const a = <p style={{ '--size': x } as CSSProperties}>It's style='top: 0' el.style.top = 0</p>\nconst b = <p style={{ '--a': 1,\n top: 0, ...more }}></p>\nconst c = <P<Row> style={look} onClick={() => { el.style.top = x }} />"}, Want: []string{
			"a.tsx:3: the style attribute" + ending, "a.tsx:4: style.top" + ending, "a.tsx:4: the style attribute" + ending,
		}},
	})
}

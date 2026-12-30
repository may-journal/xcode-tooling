package script

// AccessAt is the property use that ends at the token, if one does.
func (c *Code) AccessAt(end int) (Access, bool) {
	start := end - 1
	if c.Is(end, "]") {
		start = c.open(end)
	}
	if a, ok := c.access(start); ok && a.Next == end+1 {
		return a, true
	}
	return Access{}, false
}

// open is the bracket that the one at the token closes, or -1.
func (c *Code) open(end int) int {
	if start, ok := c.pairs[end]; ok && start < end {
		return start
	}
	return -1
}

// Inner is the last token of the value in round brackets that end at the token, without a type it is cast to.
// It is -1 when the brackets hold nothing, as in a call, so each step inward ends before the last.
func (c *Code) Inner(end int) int {
	start := c.open(end) + 1
	if start == 0 || start == end {
		return -1
	}
	return c.End(start)
}

// End is the last token of the value that starts at the token: a name with each property and call after it.
func (c *Code) End(start int) int {
	end := max(start, c.Close(start))
	for next := c.follows(end); next > end; next = c.follows(end) {
		end = next
	}
	return end
}

// follows is the last token of the property or call after a value, or the value's own last token.
func (c *Code) follows(end int) int {
	at := end + 1
	if a, ok := c.access(at); ok {
		return a.Next - 1
	}
	if c.Is(at, "?.") {
		at++
	}
	if c.Is(at, "(") || c.Is(at, "[") {
		return c.Close(at)
	}
	return end
}

// start is the first token of the value that ends at the token.
func (c *Code) start(end int) int {
	if a, ok := c.AccessAt(end); ok {
		return c.start(a.Object)
	}
	open := c.open(end)
	if open < 0 {
		return end
	}
	if c.Is(open, "(") && c.endsValue(open-1) {
		return c.start(open - 1)
	}
	return open
}

// AssignArgs is Args for a use of Object.assign, and none for any other.
func (c *Code) AssignArgs(a Access) []int {
	if a.Name != "assign" || c.At(a.Object).Value != "Object" {
		return nil
	}
	return c.Args(a.Next)
}

// Named is the variable that keeps the property's value, as in const name = object.property.
func (c *Code) Named(a Access) (string, bool) {
	if c.follows(a.Next-1) != a.Next-1 {
		return "", false
	}
	at := c.start(a.Next-1) - 1
	if !c.Is(at, "=") {
		return "", false
	}
	at--
	if c.Is(at-1, ":") {
		at -= 2
	}
	return c.At(at).Value, c.At(at).Kind == Name && !isDot(c.At(at-1))
}

// Unpacked is each variable that takes the named property out of an object, as in const { property: name } = object.
func (c *Code) Unpacked(property string) []string {
	var names []string
	for at := range c.Tokens {
		if !c.Is(c.Close(at)+1, "=") {
			continue
		}
		for _, item := range c.Fields(at) {
			if name, _ := c.Key(item); name == property {
				names = append(names, c.unpackedAs(item))
			}
		}
	}
	return names
}

func (c *Code) unpackedAs(item int) string {
	if c.Is(item+1, ":") {
		item += 2
	}
	return c.At(item).Value
}

// Constant is the first token of what a const of this name holds, or an empty mark without one.
func (c *Code) Constant(name string) Token {
	for at := range c.Tokens {
		isConst := c.At(at).Value == "const" && c.At(at+1).Value == name
		if isConst && c.Is(at+2, "=") {
			return c.At(at + 3)
		}
	}
	return Token{Kind: Mark}
}

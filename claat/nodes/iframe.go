package nodes

// iframe allowlist - set of domains allow to embed iframes in a codelab.
// TODO make this configurable somehow
var IframeAllowlist = map[string]bool{
	"carto.com":        true,
	"codepen.io":       true,
	"dartlang.org":     true,
	"dartpad.dev":      true,
	"github.com":       true,
	"glitch.com":       true,
	"google.com":       true,
	"google.dev":       true,
	"observablehq.com": true,
	"repl.it":          true,
	"web.dev":          true,
}

// NewIframeNode creates a new embedded iframe.
func NewIframeNode(url string) *IframeNode {
	return &IframeNode{
		node: node{typ: NodeIframe},
		URL:  url,
	}
}

// IframeNode is an embeddes iframe.
type IframeNode struct {
	node
	URL string
}

// Empty returns true if iframe's URL field is empty.
func (iframe *IframeNode) Empty() bool {
	return iframe.URL == ""
}

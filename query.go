/*
Package htmlquery provides extract data from HTML documents using XPath expression.
*/
package htmlquery

import (
	"io"
	"net/http"

	"github.com/antchfx/xpath"
	"golang.org/x/net/html"
)

var _ xpath.NodeNavigator = &NodeNavigator{}

// CreateXPathNavigator creates a new xpath.NodeNavigator for the specified html.Node.
func CreateXPathNavigator(top *html.Node) *NodeNavigator { _ = "STUB: not implemented"; return nil }

// Find is like QueryAll but Will panics if the expression `expr` cannot be parsed.
//
// See `QueryAll()` function.
func Find(top *html.Node, expr string) []*html.Node { _ = "STUB: not implemented"; return nil }

// FindOne is like Query but will panics if the expression `expr` cannot be parsed.
// See `Query()` function.
func FindOne(top *html.Node, expr string) *html.Node { _ = "STUB: not implemented"; return nil }

// QueryAll searches the html.Node that matches by the specified XPath expr.
// Return an error if the expression `expr` cannot be parsed.
func QueryAll(top *html.Node, expr string) ([]*html.Node, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Query runs the given XPath expression against the given html.Node and
// returns the first matching html.Node, or nil if no matches are found.
//
// Returns an error if the expression `expr` cannot be parsed.
func Query(top *html.Node, expr string) (*html.Node, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// QuerySelector returns the first matched html.Node by the specified XPath selector.
func QuerySelector(top *html.Node, selector *xpath.Expr) *html.Node {
	_ = "STUB: not implemented"
	return nil
}

// QuerySelectorAll searches all of the html.Node that matches the specified XPath selectors.
func QuerySelectorAll(top *html.Node, selector *xpath.Expr) []*html.Node {
	_ = "STUB: not implemented"
	return nil
}

// LoadURL loads the HTML document from the specified URL. Default HTTP Client.
func LoadURL(url string) (*html.Node, error) { _ = "STUB: not implemented"; return nil, nil }

// LoadURLWithCustomClient loads the HTML document from the specified URL. Default enabling gzip on a HTTP request.
// Custom HTTP Client.
func LoadURLWithClient(url string, client *http.Client) (*html.Node, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Enable gzip compression.

// LoadDoc loads the HTML document from the specified file path.
func LoadDoc(path string) (*html.Node, error) { _ = "STUB: not implemented"; return nil, nil }

func getCurrentNode(n *NodeNavigator) *html.Node { _ = "STUB: not implemented"; return nil }

// Parse returns the parse tree for the HTML from the given Reader.
func Parse(r io.Reader) (*html.Node, error) {
	_ = "STUB: not implemented"
	return nil,

		// InnerText returns the text between the start and end tags of the object.
		nil
}

func InnerText(n *html.Node) string { _ = "STUB: not implemented"; return "" }

// SelectAttr returns the attribute value with the specified name.
func SelectAttr(n *html.Node, name string) (val string) { _ = "STUB: not implemented"; return "" }

// ExistsAttr returns whether attribute with specified name exists.
func ExistsAttr(n *html.Node, name string) bool { _ = "STUB: not implemented"; return false }

// OutputHTML returns the text including tags name.
func OutputHTML(n *html.Node, self bool) string { _ = "STUB: not implemented"; return "" }

type NodeNavigator struct {
	root, curr *html.Node
	attr       int
}

func (h *NodeNavigator) Current() *html.Node { _ = "STUB: not implemented"; return nil }

func (h *NodeNavigator) NodeType() xpath.NodeType {
	_ = "STUB: not implemented"
	return *new(xpath.NodeType)
}

// ignored <!DOCTYPE HTML> declare and as Root-Node type.

func (h *NodeNavigator) LocalName() string { _ = "STUB: not implemented"; return "" }

func (*NodeNavigator) Prefix() string { _ = "STUB: not implemented"; return "" }

func (h *NodeNavigator) Value() string { _ = "STUB: not implemented"; return "" }

func (h *NodeNavigator) Copy() xpath.NodeNavigator {
	_ = "STUB: not implemented"
	return *new(xpath.NodeNavigator)
}

func (h *NodeNavigator) MoveToRoot() { _ = "STUB: not implemented"; return }

func (h *NodeNavigator) MoveToParent() bool { _ = "STUB: not implemented"; return false }

func (h *NodeNavigator) MoveToNextAttribute() bool { _ = "STUB: not implemented"; return false }

func (h *NodeNavigator) MoveToChild() bool { _ = "STUB: not implemented"; return false }

func (h *NodeNavigator) MoveToFirst() bool { _ = "STUB: not implemented"; return false }

func (h *NodeNavigator) String() string { _ = "STUB: not implemented"; return "" }

func (h *NodeNavigator) MoveToNext() bool { _ = "STUB: not implemented"; return false }

func (h *NodeNavigator) MoveToPrevious() bool { _ = "STUB: not implemented"; return false }

func (h *NodeNavigator) MoveTo(other xpath.NodeNavigator) bool {
	_ = "STUB: not implemented"
	return false
}

package router

import (
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"strings"
)

type Handler func(req *request.Request, w *response.Writer) error

type Node struct {
	part     string
	children []*Node
	isWild   bool
	handlers map[string]Handler // method -> handler
}

type Router struct {
	root *Node
}

func NewRouter() *Router {
	return &Router{
		root: &Node{
			handlers: make(map[string]Handler),
		},
	}
}

func (r *Router) GET(pattern string, handler Handler) {
	r.Handle("GET", pattern, handler)
}

func (r *Router) POST(pattern string, handler Handler) {
	r.Handle("POST", pattern, handler)
}

func (r *Router) Handle(method, pattern string, handler Handler) {
	parts := parsePattern(pattern)
	r.root.insert(method, parts, 0, handler)
}

func parsePattern(pattern string) []string {
	vs := strings.Split(pattern, "/")
	parts := make([]string, 0)
	for _, item := range vs {
		if item != "" {
			parts = append(parts, item)
			if item[0] == '*' {
				break
			}
		}
	}
	return parts
}

func (n *Node) insert(method string, parts []string, height int, handler Handler) {
	if len(parts) == height {
		if n.handlers == nil {
			n.handlers = make(map[string]Handler)
		}
		n.handlers[method] = handler
		return
	}

	part := parts[height]
	var child *Node
	for _, c := range n.children {
		if c.part == part {
			child = c
			break
		}
	}

	if child == nil {
		isWild := part[0] == '*' || part[0] == ':'
		child = &Node{
			part:     part,
			isWild:   isWild,
			handlers: make(map[string]Handler),
		}
		n.children = append(n.children, child)
	}

	child.insert(method, parts, height+1, handler)
}

func (r *Router) Match(method, path string) (Handler, map[string]string) {
	searchParts := parsePattern(path)
	params := make(map[string]string)

	node := r.root.search(searchParts, 0, params)
	if node == nil {
		return nil, nil
	}

	handler, ok := node.handlers[method]
	if !ok {
		return nil, nil
	}

	return handler, params
}

func (n *Node) search(parts []string, height int, params map[string]string) *Node {
	if len(parts) == height || strings.HasPrefix(n.part, "*") {
		if len(n.handlers) > 0 {
			if strings.HasPrefix(n.part, "*") {
				wildcardName := n.part[1:]
				if wildcardName != "" {
					params[wildcardName] = "/" + strings.Join(parts[height-1:], "/")
				}
			}
			return n
		}
		return nil
	}

	part := parts[height]
	// Search exact matches first
	for _, child := range n.children {
		if child.part == part && !child.isWild {
			res := child.search(parts, height+1, params)
			if res != nil {
				return res
			}
		}
	}

	// Fallback to dynamic matches (parameter :name or wildcard *name)
	for _, child := range n.children {
		if child.isWild {
			if strings.HasPrefix(child.part, ":") {
				paramName := child.part[1:]
				res := child.search(parts, height+1, params)
				if res != nil {
					params[paramName] = part
					return res
				}
			} else if strings.HasPrefix(child.part, "*") {
				res := child.search(parts, height+1, params)
				if res != nil {
					return res
				}
			}
		}
	}

	return nil
}

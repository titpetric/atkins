package runner

import (
	"fmt"
	"sort"
	"strings"

	"github.com/titpetric/atkins/model"
	"github.com/titpetric/atkins/treeview"
)

// FlowNode is one job in the pipeline graph, keyed by its pipeline path and target name.
type FlowNode struct {
	ID     string `json:"id" yaml:"id"`
	Path   string `json:"path" yaml:"path"`
	Target string `json:"target" yaml:"target"`
	Desc   string `json:"desc,omitempty" yaml:"desc,omitempty"`
}

// FlowEdge joins two flow nodes; Kind is depends_on, task or atkins.
type FlowEdge struct {
	From string `json:"from" yaml:"from"`
	To   string `json:"to" yaml:"to"`
	Kind string `json:"kind" yaml:"kind"`
}

// Flow is the job graph the pipelines declare.
type Flow struct {
	Nodes []FlowNode `json:"nodes" yaml:"nodes"`
	Edges []FlowEdge `json:"edges" yaml:"edges"`
}

// flowKey identifies a node by the pipeline path and the job name.
type flowKey struct {
	path   string
	target string
}

// flowPath returns the path that identifies a pipeline's nodes.
func flowPath(p *model.Pipeline) string {
	switch {
	case p.Path != "":
		return p.Path
	case p.Name != "":
		return p.Name
	}
	return "pipeline"
}

// flowID joins a path and a target into a node ID.
func flowID(key flowKey) string {
	return key.path + "#" + key.target
}

// flowResolver resolves a task reference across the pipelines by name, alias, a unique suffix, then the referring pipeline.
func flowResolver(pipelines []*model.Pipeline) func(path, target string) flowKey {
	return func(path, target string) flowKey {
		for _, p := range pipelines {
			if _, ok := p.GetJobs()[target]; ok {
				return flowKey{path: flowPath(p), target: target}
			}
		}
		for _, p := range pipelines {
			if name, ok := p.GetAliases()[target]; ok {
				return flowKey{path: flowPath(p), target: name}
			}
		}

		var match flowKey
		found := 0
		suffix := strings.ToLower(target)
		for _, p := range pipelines {
			for _, name := range p.JobNames() {
				if strings.HasSuffix(strings.ToLower(name), suffix) {
					match = flowKey{path: flowPath(p), target: name}
					found++
				}
			}
		}
		if found == 1 {
			return match
		}
		return flowKey{path: path, target: target}
	}
}

// BuildFlow returns the job graph of the pipelines: a node per job and an edge per reference.
func BuildFlow(pipelines []*model.Pipeline) Flow {
	var flow Flow
	nodes := make(map[string]int)
	edges := make(map[FlowEdge]struct{})
	resolve := flowResolver(pipelines)

	addNode := func(key flowKey, desc string) string {
		id := flowID(key)
		if at, ok := nodes[id]; ok {
			if flow.Nodes[at].Desc == "" {
				flow.Nodes[at].Desc = desc
			}
			return id
		}
		nodes[id] = len(flow.Nodes)
		flow.Nodes = append(flow.Nodes, FlowNode{
			ID:     id,
			Path:   key.path,
			Target: key.target,
			Desc:   desc,
		})
		return id
	}

	addEdge := func(from, to, kind string) {
		edges[FlowEdge{From: from, To: to, Kind: kind}] = struct{}{}
	}

	for _, p := range pipelines {
		active := withoutInactiveJobs(p)
		if !active.HasJobs() {
			continue
		}

		path := flowPath(active)
		jobs := active.GetJobs()
		names := treeview.SortJobsByDepth(active.JobNames())
		for _, name := range names {
			addNode(flowKey{path: path, target: name}, jobs[name].Desc)
		}

		for _, name := range names {
			job := jobs[name]
			from := flowID(flowKey{path: path, target: name})

			for _, dep := range GetDependencies(job.DependsOn) {
				key := resolve(path, dep)
				addEdge(from, addNode(key, ""), "depends_on")
			}

			for _, step := range job.Children() {
				for _, task := range step.Tasks() {
					key := resolve(path, strings.TrimPrefix(task, ":"))
					addEdge(from, addNode(key, ""), "task")
				}
				for _, cmd := range step.Commands() {
					if target, ok := atkinsTarget(cmd); ok {
						key := resolve(path, target)
						addEdge(from, addNode(key, ""), "atkins")
					}
				}
			}
		}
	}

	flow.Edges = make([]FlowEdge, 0, len(edges))
	for edge := range edges {
		flow.Edges = append(flow.Edges, edge)
	}
	sort.Slice(flow.Edges, func(i, j int) bool {
		a, b := flow.Edges[i], flow.Edges[j]
		if a.From != b.From {
			return a.From < b.From
		}
		if a.To != b.To {
			return a.To < b.To
		}
		return a.Kind < b.Kind
	})

	return flow
}

// atkinsTarget returns the job an atkins command runs, default when it names none.
func atkinsTarget(command string) (string, bool) {
	fields := strings.Fields(command)
	if len(fields) == 0 || fields[0] != "atkins" {
		return "", false
	}

	args := fields[1:]
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		switch {
		case arg == "run":
		case strings.HasPrefix(arg, "-"):
			if !strings.Contains(arg, "=") && atkinsFlagTakesValue(arg) {
				if len(args) > 0 {
					args = args[1:]
				}
			}
		default:
			return strings.TrimPrefix(arg, ":"), true
		}
	}

	return "default", true
}

// atkinsFlagTakesValue reports whether an atkins flag consumes the argument after it.
func atkinsFlagTakesValue(arg string) bool {
	switch arg {
	case "-f", "--file", "-w", "--working-directory", "--log", "--db", "--older-than", "--limit":
		return true
	}
	return false
}

// FlowPuml returns the flow as a PlantUML component diagram.
func FlowPuml(flow Flow) string {
	var out strings.Builder
	aliases := make(map[string]string)

	paths := make([]string, 0, 1)
	byPath := make(map[string][]FlowNode)
	for _, node := range flow.Nodes {
		if _, ok := byPath[node.Path]; !ok {
			paths = append(paths, node.Path)
		}
		byPath[node.Path] = append(byPath[node.Path], node)
	}

	out.WriteString("@startuml\n")
	for _, path := range paths {
		if len(paths) > 1 {
			fmt.Fprintf(&out, "package %q {\n", path)
		}
		for _, node := range byPath[path] {
			alias := fmt.Sprintf("n%d", len(aliases))
			aliases[node.ID] = alias
			fmt.Fprintf(&out, "  rectangle %q as %s\n", node.Target, alias)
		}
		if len(paths) > 1 {
			out.WriteString("}\n")
		}
	}

	for _, edge := range flow.Edges {
		from, fromOK := aliases[edge.From]
		to, toOK := aliases[edge.To]
		if !fromOK || !toOK {
			continue
		}
		fmt.Fprintf(&out, "%s --> %s : %s\n", from, to, edge.Kind)
	}
	out.WriteString("@enduml\n")

	return out.String()
}

package runner

import (
	"testing"

	"github.com/titpetric/atkins/internal/assert"
	"github.com/titpetric/atkins/model"
)

// TestBuildFlow checks the graph carries a node per job and an edge per
// depends_on, task: and atkins command reference.
func TestBuildFlow(t *testing.T) {
	t.Parallel()

	pipeline := &model.Pipeline{
		Name: "Probe",
		Path: "/ws/atkins.yml",
		Jobs: map[string]*model.Job{
			"default": {
				Desc:      "Run everything",
				DependsOn: model.Dependencies{"fmt"},
				Steps: []*model.Step{
					{Task: "build test"},
					{Run: "atkins deploy"},
					{Run: "atkins"},
					{Run: "atkins run lint"},
					{Run: "atkins -f other.yml release"},
					{Run: "echo atkins no"},
				},
			},
			"build":     {},
			"test":      {},
			"fmt":       {},
			"deploy":    {},
			"lint":      {},
			"release":   {},
			"inactive":  {Inactive: true},
			"alias":     {Aliases: []string{"aliased"}},
			"usesalias": {Steps: []*model.Step{{Task: ":aliased"}}},
			"broken":    {Steps: []*model.Step{{Task: "missing"}, {Run: "atkins nowhere"}}},
		},
	}

	flow := BuildFlow([]*model.Pipeline{pipeline})
	edges := flowEdgeSet(flow)

	assert.Len(t, flow.Nodes, 12, "every active job and every unresolved reference")
	assert.NotContains(t, flowNodeSet(flow), "/ws/atkins.yml#inactive", "a when: excluded job stays out")

	for _, want := range []FlowEdge{
		{From: "/ws/atkins.yml#default", To: "/ws/atkins.yml#fmt", Kind: "depends_on"},
		{From: "/ws/atkins.yml#default", To: "/ws/atkins.yml#build", Kind: "task"},
		{From: "/ws/atkins.yml#default", To: "/ws/atkins.yml#test", Kind: "task"},
		{From: "/ws/atkins.yml#default", To: "/ws/atkins.yml#deploy", Kind: "atkins"},
		{From: "/ws/atkins.yml#default", To: "/ws/atkins.yml#default", Kind: "atkins"},
		{From: "/ws/atkins.yml#default", To: "/ws/atkins.yml#lint", Kind: "atkins"},
		{From: "/ws/atkins.yml#default", To: "/ws/atkins.yml#release", Kind: "atkins"},
		{From: "/ws/atkins.yml#usesalias", To: "/ws/atkins.yml#alias", Kind: "task"},
		{From: "/ws/atkins.yml#broken", To: "/ws/atkins.yml#missing", Kind: "task"},
		{From: "/ws/atkins.yml#broken", To: "/ws/atkins.yml#nowhere", Kind: "atkins"},
	} {
		assert.True(t, edges[want], "missing edge %v", want)
	}
	assert.Len(t, edges, 10)
}

// TestBuildFlowCrossPipeline checks a reference resolves to the pipeline
// that declares the job.
func TestBuildFlowCrossPipeline(t *testing.T) {
	t.Parallel()

	first := &model.Pipeline{
		Path: "/ws/a.yml",
		Jobs: map[string]*model.Job{
			"default": {DependsOn: model.Dependencies{"build"}},
		},
	}
	second := &model.Pipeline{
		Path: "/ws/b.yml",
		Jobs: map[string]*model.Job{
			"build": {},
		},
	}

	flow := BuildFlow([]*model.Pipeline{first, second})

	assert.Equal(t, []FlowEdge{
		{From: "/ws/a.yml#default", To: "/ws/b.yml#build", Kind: "depends_on"},
	}, flow.Edges)
}

// TestBuildFlowFuzzySuffix checks a task reference a unique job suffix
// matches links that job; an ambiguous one stays a node of its own.
func TestBuildFlowFuzzySuffix(t *testing.T) {
	t.Parallel()

	pipeline := &model.Pipeline{
		Path: "/ws/a.yml",
		Jobs: map[string]*model.Job{
			"go:build": {},
			"go:test":  {},
			"py:test":  {},
			"caller": {
				Steps: []*model.Step{{Task: "build"}, {Task: "test"}},
			},
		},
	}

	flow := BuildFlow([]*model.Pipeline{pipeline})
	edges := flowEdgeSet(flow)
	nodes := flowNodeSet(flow)

	assert.True(t, edges[FlowEdge{From: "/ws/a.yml#caller", To: "/ws/a.yml#go:build", Kind: "task"}])
	assert.True(t, edges[FlowEdge{From: "/ws/a.yml#caller", To: "/ws/a.yml#test", Kind: "task"}])
	assert.True(t, nodes["/ws/a.yml#test"], "an ambiguous suffix keeps its own node")
}

// TestFlowPuml checks the diagram declares a rectangle per node and an
// arrow per edge, with a package when the paths differ.
func TestFlowPuml(t *testing.T) {
	t.Parallel()

	flow := Flow{
		Nodes: []FlowNode{
			{ID: "a#default", Path: "a", Target: "default"},
			{ID: "a#build", Path: "a", Target: "build"},
		},
		Edges: []FlowEdge{
			{From: "a#default", To: "a#build", Kind: "depends_on"},
		},
	}

	assert.Equal(t, "@startuml\n"+
		"  rectangle \"default\" as n0\n"+
		"  rectangle \"build\" as n1\n"+
		"n0 --> n1 : depends_on\n"+
		"@enduml\n", FlowPuml(flow))

	split := Flow{
		Nodes: []FlowNode{
			{ID: "a#default", Path: "a", Target: "default"},
			{ID: "b#build", Path: "b", Target: "build"},
		},
		Edges: []FlowEdge{
			{From: "a#default", To: "b#build", Kind: "task"},
		},
	}

	puml := FlowPuml(split)
	assert.Contains(t, puml, "package \"a\" {\n")
	assert.Contains(t, puml, "package \"b\" {\n")
	assert.Contains(t, puml, "n0 --> n1 : task\n")
}

// TestAtkinsTarget checks the job a command names: the run word, flags
// and their values go, and no job name is the default job.
func TestAtkinsTarget(t *testing.T) {
	t.Parallel()

	tests := []struct {
		command string
		target  string
		ok      bool
	}{
		{command: "", ok: false},
		{command: "echo atkins build", ok: false},
		{command: "atkins.yml", ok: false},
		{command: "atkins", target: "default", ok: true},
		{command: "atkins run", target: "default", ok: true},
		{command: "atkins --help", target: "default", ok: true},
		{command: "atkins build", target: "build", ok: true},
		{command: "atkins run build", target: "build", ok: true},
		{command: "atkins :build", target: "build", ok: true},
		{command: "atkins -f other.yml build", target: "build", ok: true},
		{command: "atkins --file=other.yml build", target: "build", ok: true},
		{command: "atkins -w sub run build", target: "build", ok: true},
	}

	for _, test := range tests {
		t.Run(test.command, func(t *testing.T) {
			target, ok := atkinsTarget(test.command)
			assert.Equal(t, test.ok, ok)
			assert.Equal(t, test.target, target)
		})
	}
}

func flowEdgeSet(flow Flow) map[FlowEdge]bool {
	result := make(map[FlowEdge]bool, len(flow.Edges))
	for _, edge := range flow.Edges {
		result[edge] = true
	}
	return result
}

func flowNodeSet(flow Flow) map[string]bool {
	result := make(map[string]bool, len(flow.Nodes))
	for _, node := range flow.Nodes {
		result[node.ID] = true
	}
	return result
}

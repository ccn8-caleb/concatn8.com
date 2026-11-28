package site

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Showcases are the visuals on the Cloud page, each drawn from a source file
// in the repository (content/showcases.yaml).
type Showcases struct {
	Intro string     `yaml:"intro"`
	Items []Showcase `yaml:"items"`
}

type Showcase struct {
	ID      string `yaml:"id"`
	Kind    string `yaml:"kind"` // cloudformation | pipeline
	Title   string `yaml:"title"`
	Summary string `yaml:"summary"`
	File    string `yaml:"file"`   // relative to the repository root
	Source  string `yaml:"source"` // link to the original
	Repo    string `yaml:"repo"`   // pipeline: owner/name, for run timings
	Branch  string `yaml:"branch"` // pipeline: branch whose latest successful run is shown
	Draft   bool   `yaml:"draft"`

	Code  string    `yaml:"-"` // the source file, for "view source"
	Stack *CFNStack `yaml:"-"`
	Pipe  *Pipeline `yaml:"-"`
}

// prepare reads and parses each showcase's source file.
func (s *Showcases) prepare(root string, drafts bool) error {
	var keep []Showcase
	seen := map[string]bool{}
	for _, sc := range s.Items {
		if sc.Draft && !drafts {
			continue
		}
		if sc.ID == "" || seen[sc.ID] {
			return fmt.Errorf("showcases.yaml: %q needs a unique id", sc.Title)
		}
		seen[sc.ID] = true
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(sc.File)))
		if err != nil {
			return fmt.Errorf("showcase %s: %w", sc.ID, err)
		}
		sc.Code = string(b)
		switch sc.Kind {
		case "cloudformation":
			sc.Stack, err = parseCFN(b)
		case "pipeline":
			sc.Pipe, err = parsePipeline(sc.File, b)
		default:
			err = fmt.Errorf("unknown kind %q (cloudformation or pipeline)", sc.Kind)
		}
		if err != nil {
			return fmt.Errorf("showcase %s (%s): %w", sc.ID, sc.File, err)
		}
		keep = append(keep, sc)
	}
	s.Items = keep
	return nil
}

// ---- CloudFormation ----------------------------------------------------

// CFNStack is a template's resources laid out by dependency, with a simulated
// deploy timeline: each resource starts once everything it depends on has
// finished and takes a typical time for its type.
type CFNStack struct {
	Resources []*CFNResource
	Edges     []Edge
	Width     int
	Height    int
	Duration  int // seconds until the stack is complete
	Events    []CFNEvent
}

type CFNResource struct {
	ID, Type   string
	Deps       []string
	Level      int
	Start, End int // simulated seconds from the start of the deploy
	X, Y, W, H int
	YAML       string
}

// Short is the type without the AWS:: prefix, e.g. "EC2 · Subnet".
func (r *CFNResource) Short() string {
	return strings.ReplaceAll(strings.TrimPrefix(r.Type, "AWS::"), "::", " · ")
}

// Label is the logical ID, shortened to fit its box.
func (r *CFNResource) Label() string { return ellipsize(r.ID, 36) }

type CFNEvent struct {
	T        int
	Resource string
	Type     string
	Status   string // CREATE_IN_PROGRESS | CREATE_COMPLETE
}

// Edge is a dependency arrow, drawn as a cubic curve from From to To.
type Edge struct {
	X1, Y1, X2, Y2 int
	From, To       string
}

// Path is the SVG path data for the edge.
func (e Edge) Path() string {
	mid := (e.X1 + e.X2) / 2
	return fmt.Sprintf("M%d %dC%d %d %d %d %d %d", e.X1, e.Y1, mid, e.Y1, mid, e.Y2, e.X2, e.Y2)
}

// typicalSeconds is roughly how long CloudFormation takes to create each
// resource type. The replay says so: it's a simulation, not a recording.
var typicalSeconds = map[string]int{
	"AWS::EC2::VPC": 15, "AWS::EC2::Subnet": 5, "AWS::EC2::InternetGateway": 3,
	"AWS::EC2::VPCGatewayAttachment": 17, "AWS::EC2::EIP": 5, "AWS::EC2::NatGateway": 105,
	"AWS::EC2::RouteTable": 3, "AWS::EC2::Route": 3, "AWS::EC2::SubnetRouteTableAssociation": 3,
	"AWS::EC2::SecurityGroup": 6, "AWS::IAM::Role": 18, "AWS::Logs::LogGroup": 3,
	"AWS::ECS::Cluster": 8, "AWS::ECS::TaskDefinition": 3, "AWS::ECS::Service": 75,
	"AWS::ElasticLoadBalancingV2::LoadBalancer": 180, "AWS::ElasticLoadBalancingV2::TargetGroup": 5,
	"AWS::ElasticLoadBalancingV2::Listener": 3, "AWS::S3::Bucket": 22,
	"AWS::CodePipeline::Pipeline": 6, "AWS::CodeBuild::Project": 5,
}

var subRefRE = regexp.MustCompile(`\$\{([A-Za-z0-9]+)(?:\.[^}]*)?\}`)

func parseCFN(b []byte) (*CFNStack, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("not a template")
	}
	res := mapValue(doc.Content[0], "Resources")
	if res == nil || res.Kind != yaml.MappingNode || len(res.Content) == 0 {
		return nil, fmt.Errorf("no Resources")
	}
	st := &CFNStack{}
	byID := map[string]*CFNResource{}
	nodes := map[string]*yaml.Node{}
	for i := 0; i+1 < len(res.Content); i += 2 {
		id, body := res.Content[i].Value, res.Content[i+1]
		r := &CFNResource{ID: id}
		if t := mapValue(body, "Type"); t != nil {
			r.Type = t.Value
		}
		st.Resources = append(st.Resources, r)
		byID[id], nodes[id] = r, body
		var buf bytes.Buffer
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		_ = enc.Encode(&yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{res.Content[i], body}})
		r.YAML = strings.TrimSpace(buf.String())
	}
	for _, r := range st.Resources {
		deps := map[string]bool{}
		body := nodes[r.ID]
		if d := mapValue(body, "DependsOn"); d != nil {
			if d.Kind == yaml.ScalarNode {
				deps[d.Value] = true
			}
			for _, n := range d.Content {
				deps[n.Value] = true
			}
		}
		collectRefs(body, deps)
		for d := range deps {
			if _, ok := byID[d]; ok && d != r.ID {
				r.Deps = append(r.Deps, d)
			}
		}
		sort.Strings(r.Deps)
	}

	// Levels (longest dependency chain) and the simulated timeline.
	done := map[string]bool{}
	var visit func(r *CFNResource, path map[string]bool) error
	visit = func(r *CFNResource, path map[string]bool) error {
		if done[r.ID] {
			return nil
		}
		if path[r.ID] {
			return fmt.Errorf("dependency cycle at %s", r.ID)
		}
		path[r.ID] = true
		for _, d := range r.Deps {
			dep := byID[d]
			if err := visit(dep, path); err != nil {
				return err
			}
			r.Level = max(r.Level, dep.Level+1)
			r.Start = max(r.Start, dep.End)
		}
		dur := typicalSeconds[r.Type]
		if dur == 0 {
			dur = 5
		}
		r.End = r.Start + dur
		st.Duration = max(st.Duration, r.End)
		done[r.ID] = true
		delete(path, r.ID)
		return nil
	}
	for _, r := range st.Resources {
		if err := visit(r, map[string]bool{}); err != nil {
			return nil, err
		}
	}
	for _, r := range st.Resources {
		st.Events = append(st.Events,
			CFNEvent{r.Start, r.ID, r.Type, "CREATE_IN_PROGRESS"},
			CFNEvent{r.End, r.ID, r.Type, "CREATE_COMPLETE"})
	}
	sort.SliceStable(st.Events, func(i, j int) bool { return st.Events[i].T < st.Events[j].T })

	// Layout: one column per level, resources stacked in template order.
	const w, h, gapX, gapY, pad = 276, 46, 56, 12, 8
	cols := map[int][]*CFNResource{}
	maxLevel := 0
	for _, r := range st.Resources {
		cols[r.Level] = append(cols[r.Level], r)
		maxLevel = max(maxLevel, r.Level)
	}
	rows := 0
	for l := 0; l <= maxLevel; l++ {
		rows = max(rows, len(cols[l]))
	}
	st.Height = pad*2 + rows*h + (rows-1)*gapY
	// Order each column by the average position of its dependencies (the
	// barycenter heuristic), so arrows cross less.
	pos := map[string]float64{}
	for l := 0; l <= maxLevel; l++ {
		col := cols[l]
		if l > 0 {
			bary := func(r *CFNResource) float64 {
				sum := 0.0
				for _, d := range r.Deps {
					sum += pos[d]
				}
				return sum / float64(max(len(r.Deps), 1))
			}
			sort.SliceStable(col, func(i, j int) bool { return bary(col[i]) < bary(col[j]) })
		}
		for i, r := range col {
			pos[r.ID] = float64(i) - float64(len(col)-1)/2 // centered, like the drawing
		}
	}
	for l := 0; l <= maxLevel; l++ {
		col := cols[l]
		top := (st.Height - (len(col)*h + (len(col)-1)*gapY)) / 2 // center each column
		for i, r := range col {
			r.X, r.Y, r.W, r.H = pad+l*(w+gapX), top+i*(h+gapY), w, h
		}
	}
	st.Width = pad*2 + (maxLevel+1)*w + maxLevel*gapX
	for _, r := range st.Resources {
		for _, d := range r.Deps {
			dep := byID[d]
			st.Edges = append(st.Edges, Edge{dep.X + dep.W, dep.Y + dep.H/2, r.X, r.Y + r.H/2, dep.ID, r.ID})
		}
	}
	return st, nil
}

// collectRefs adds every resource name n refers to: !Ref, !GetAtt, !Sub and
// their long forms ({Ref: x}, {Fn::GetAtt: [x, attr]}, {Fn::Sub: "..."}).
func collectRefs(n *yaml.Node, out map[string]bool) {
	if n == nil {
		return
	}
	switch n.Tag {
	case "!Ref":
		out[n.Value] = true
	case "!GetAtt":
		if n.Kind == yaml.ScalarNode {
			out[strings.SplitN(n.Value, ".", 2)[0]] = true
		} else if len(n.Content) > 0 {
			out[n.Content[0].Value] = true
		}
	case "!Sub":
		s := n.Value
		if n.Kind == yaml.SequenceNode && len(n.Content) > 0 {
			s = n.Content[0].Value
		}
		for _, m := range subRefRE.FindAllStringSubmatch(s, -1) {
			out[m[1]] = true
		}
	}
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i].Value, n.Content[i+1]
			switch k {
			case "Ref":
				out[v.Value] = true
			case "Fn::GetAtt":
				if v.Kind == yaml.ScalarNode {
					out[strings.SplitN(v.Value, ".", 2)[0]] = true
				} else if len(v.Content) > 0 {
					out[v.Content[0].Value] = true
				}
			case "Fn::Sub":
				s := v.Value
				if v.Kind == yaml.SequenceNode && len(v.Content) > 0 {
					s = v.Content[0].Value
				}
				for _, m := range subRefRE.FindAllStringSubmatch(s, -1) {
					out[m[1]] = true
				}
			}
		}
	}
	for _, c := range n.Content {
		collectRefs(c, out)
	}
}

func mapValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func ellipsize(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// ---- Pipelines ---------------------------------------------------------

// Pipeline is a CI workflow as columns of jobs: GitHub Actions columns are
// levels of `needs`, GitLab CI columns are its stages.
type Pipeline struct {
	System   string // "GitHub Actions" | "GitLab CI"
	Triggers []string
	Columns  []PipeColumn
	Edges    []Edge
	Width    int
	Height   int
	Run      *WorkflowRun // latest successful run, when known
}

type PipeColumn struct {
	Title string
	Jobs  []*PipeJob
}

type PipeJob struct {
	Key, Name  string
	Needs      []string
	When       string // condition, shortened (GitHub `if`, GitLab rules/only)
	Steps      []string
	X, Y, W, H int
	Seconds    int    // from the latest run
	Conclusion string // from the latest run
}

func parsePipeline(file string, b []byte) (*Pipeline, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(b, &root); err != nil {
		return nil, err
	}
	if len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("not a pipeline file")
	}
	doc := root.Content[0]
	var p *Pipeline
	var err error
	if strings.Contains(file, ".github/workflows/") {
		p, err = parseGitHubActions(doc)
	} else if strings.HasSuffix(file, ".gitlab-ci.yml") || mapValue(doc, "stages") != nil {
		p, err = parseGitLabCI(doc)
	} else {
		return nil, fmt.Errorf("can't tell whether this is GitHub Actions or GitLab CI")
	}
	if err != nil {
		return nil, err
	}
	p.layout()
	return p, nil
}

func parseGitHubActions(doc *yaml.Node) (*Pipeline, error) {
	p := &Pipeline{System: "GitHub Actions"}
	// "on" decodes as the boolean key true in YAML 1.1; yaml.v3 keeps "on".
	if on := mapValue(doc, "on"); on != nil {
		switch on.Kind {
		case yaml.ScalarNode:
			p.Triggers = append(p.Triggers, on.Value)
		case yaml.SequenceNode:
			for _, n := range on.Content {
				p.Triggers = append(p.Triggers, n.Value)
			}
		case yaml.MappingNode:
			for i := 0; i+1 < len(on.Content); i += 2 {
				p.Triggers = append(p.Triggers, ellipsize(describeTrigger(on.Content[i].Value, on.Content[i+1]), 34))
			}
		}
	}
	jobs := mapValue(doc, "jobs")
	if jobs == nil || jobs.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("no jobs")
	}
	byKey := map[string]*PipeJob{}
	var order []*PipeJob
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		key, body := jobs.Content[i].Value, jobs.Content[i+1]
		j := &PipeJob{Key: key, Name: key}
		if n := mapValue(body, "name"); n != nil {
			j.Name = n.Value
		}
		if n := mapValue(body, "needs"); n != nil {
			if n.Kind == yaml.ScalarNode {
				j.Needs = []string{n.Value}
			}
			for _, c := range n.Content {
				j.Needs = append(j.Needs, c.Value)
			}
		}
		if n := mapValue(body, "if"); n != nil {
			j.When = shortCondition(n.Value)
		}
		if env := mapValue(body, "environment"); env != nil {
			if env.Kind == yaml.ScalarNode {
				j.Steps = append(j.Steps, "environment: "+env.Value)
			} else if name := mapValue(env, "name"); name != nil {
				j.Steps = append(j.Steps, "environment: "+name.Value)
			}
		}
		if steps := mapValue(body, "steps"); steps != nil {
			for _, s := range steps.Content {
				j.Steps = append(j.Steps, ellipsize(stepLabel(s), 34))
			}
		}
		byKey[key] = j
		order = append(order, j)
	}
	// Columns by longest chain of needs.
	level := map[string]int{}
	var depth func(j *PipeJob, seen map[string]bool) int
	depth = func(j *PipeJob, seen map[string]bool) int {
		if l, ok := level[j.Key]; ok {
			return l
		}
		if seen[j.Key] {
			return 0
		}
		seen[j.Key] = true
		l := 0
		for _, n := range j.Needs {
			if dep := byKey[n]; dep != nil {
				l = max(l, depth(dep, seen)+1)
			}
		}
		level[j.Key] = l
		return l
	}
	for _, j := range order {
		l := depth(j, map[string]bool{})
		for len(p.Columns) <= l {
			p.Columns = append(p.Columns, PipeColumn{})
		}
		p.Columns[l].Jobs = append(p.Columns[l].Jobs, j)
	}
	return p, nil
}

// describeTrigger turns an `on:` entry into a short line, e.g.
// "push: master, development" or "schedule: 17 3 * * 1".
func describeTrigger(event string, n *yaml.Node) string {
	var parts []string
	if b := mapValue(n, "branches"); b != nil {
		for _, c := range b.Content {
			parts = append(parts, c.Value)
		}
	}
	if event == "schedule" {
		for _, c := range n.Content {
			if cron := mapValue(c, "cron"); cron != nil {
				parts = append(parts, cron.Value)
			}
		}
	}
	if len(parts) == 0 {
		return event
	}
	return event + ": " + strings.Join(parts, ", ")
}

func stepLabel(s *yaml.Node) string {
	if n := mapValue(s, "name"); n != nil {
		return n.Value
	}
	if n := mapValue(s, "uses"); n != nil {
		return n.Value
	}
	if n := mapValue(s, "run"); n != nil {
		return strings.SplitN(strings.TrimSpace(n.Value), "\n", 2)[0]
	}
	return "step"
}

var refBranchRE = regexp.MustCompile(`github\.ref\s*==\s*'refs/heads/([^']+)'`)

// shortCondition rewrites common GitHub `if:` expressions into plain words.
func shortCondition(s string) string {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(s), "}}"), "${{"))
	var parts []string
	if m := refBranchRE.FindStringSubmatch(s); m != nil {
		parts = append(parts, m[1]+" only")
	}
	if strings.Contains(s, "github.event_name != 'pull_request'") {
		parts = append(parts, "not on PRs")
	}
	if len(parts) == 0 {
		return ellipsize(s, 40)
	}
	return strings.Join(parts, ", ")
}

// GitLab CI keywords that aren't jobs.
var gitlabReserved = map[string]bool{
	"stages": true, "variables": true, "default": true, "include": true, "workflow": true,
	"image": true, "services": true, "before_script": true, "after_script": true, "cache": true,
}

func parseGitLabCI(doc *yaml.Node) (*Pipeline, error) {
	p := &Pipeline{System: "GitLab CI"}
	stages := []string{"build", "test", "deploy"}
	if s := mapValue(doc, "stages"); s != nil {
		stages = nil
		for _, c := range s.Content {
			stages = append(stages, c.Value)
		}
	}
	col := map[string]int{}
	for i, s := range stages {
		col[s] = i
		p.Columns = append(p.Columns, PipeColumn{Title: s})
	}
	if wf := mapValue(doc, "workflow"); wf != nil {
		if rules := mapValue(wf, "rules"); rules != nil {
			for _, r := range rules.Content {
				if ifn := mapValue(r, "if"); ifn != nil {
					p.Triggers = append(p.Triggers, ellipsize(ifn.Value, 48))
				}
			}
		}
	}
	for i := 0; i+1 < len(doc.Content); i += 2 {
		key, body := doc.Content[i].Value, doc.Content[i+1]
		if gitlabReserved[key] || strings.HasPrefix(key, ".") || body.Kind != yaml.MappingNode {
			continue
		}
		j := &PipeJob{Key: key, Name: key}
		stage := "test"
		if s := mapValue(body, "stage"); s != nil {
			stage = s.Value
		}
		c, ok := col[stage]
		if !ok {
			return nil, fmt.Errorf("job %s: stage %q isn't in stages", key, stage)
		}
		if n := mapValue(body, "needs"); n != nil {
			j.Needs = []string{} // present, even if empty: `needs: []` starts the job at once
			for _, c := range n.Content {
				if c.Kind == yaml.MappingNode {
					if jn := mapValue(c, "job"); jn != nil {
						j.Needs = append(j.Needs, jn.Value)
					}
				} else {
					j.Needs = append(j.Needs, c.Value)
				}
			}
		}
		if rules := mapValue(body, "rules"); rules != nil && len(rules.Content) > 0 {
			if ifn := mapValue(rules.Content[0], "if"); ifn != nil {
				j.When = ellipsize(ifn.Value, 40)
			}
		} else if only := mapValue(body, "only"); only != nil {
			var names []string
			for _, c := range only.Content {
				names = append(names, c.Value)
			}
			j.When = "only: " + strings.Join(names, ", ")
		}
		if env := mapValue(body, "environment"); env != nil {
			name := env.Value
			if n := mapValue(env, "name"); n != nil {
				name = n.Value
			}
			j.Steps = append(j.Steps, "environment: "+name)
		}
		if script := mapValue(body, "script"); script != nil {
			if script.Kind == yaml.ScalarNode {
				j.Steps = append(j.Steps, ellipsize(script.Value, 34))
			}
			for _, s := range script.Content {
				j.Steps = append(j.Steps, ellipsize(strings.SplitN(s.Value, "\n", 2)[0], 34))
			}
		}
		p.Columns[c].Jobs = append(p.Columns[c].Jobs, j)
	}
	// GitLab runs stages in order: without needs, a job waits for the whole
	// previous stage, so draw it from every job there.
	for c := 1; c < len(p.Columns); c++ {
		for _, j := range p.Columns[c].Jobs {
			if j.Needs == nil { // no needs key: wait for the whole previous stage
				for _, prev := range p.Columns[c-1].Jobs {
					j.Needs = append(j.Needs, prev.Key)
				}
			}
		}
	}
	return p, nil
}

const maxSteps = 6

// Visible are the steps drawn in the box (the rest are summarised).
func (j *PipeJob) Visible() []string {
	if len(j.Steps) > maxSteps {
		return j.Steps[:maxSteps-1]
	}
	return j.Steps
}

// More is how many steps aren't drawn.
func (j *PipeJob) More() int {
	if len(j.Steps) > maxSteps {
		return len(j.Steps) - (maxSteps - 1)
	}
	return 0
}

// StepY is the baseline of step i inside the job box.
func (j *PipeJob) StepY(i int) int { return j.Y + 52 + i*17 }

func (p *Pipeline) layout() {
	const w, gapX, gapY, pad, trigW = 272, 48, 14, 8, TriggerW
	x0 := pad + trigW + gapX
	byKey := map[string]*PipeJob{}
	colHeights := make([]int, len(p.Columns))
	top := pad
	if len(p.Columns) > 0 && p.Columns[0].Title != "" {
		top += 22 // room for GitLab stage names
	}
	for c, col := range p.Columns {
		y := top
		for _, j := range col.Jobs {
			lines := len(j.Visible())
			if j.More() > 0 {
				lines++
			}
			j.W, j.H = w, 44+lines*17
			if j.When != "" {
				j.H += 8
			}
			j.X, j.Y = x0+c*(w+gapX), y
			y += j.H + gapY
			byKey[j.Key] = j
		}
		colHeights[c] = y - gapY + pad
	}
	p.Height = max(pad*2+len(p.Triggers)*30, 120)
	for _, h := range colHeights {
		p.Height = max(p.Height, h)
	}
	p.Width = x0 + len(p.Columns)*(w+gapX) - gapX + pad
	// Jobs with no needs start from the triggers.
	for _, col := range p.Columns {
		for _, j := range col.Jobs {
			if len(j.Needs) == 0 {
				p.Edges = append(p.Edges, Edge{pad + trigW, p.TriggerMid(), j.X, j.Y + 22, "", j.Key})
			}
			for _, n := range j.Needs {
				if dep := byKey[n]; dep != nil {
					p.Edges = append(p.Edges, Edge{dep.X + dep.W, dep.Y + 22, j.X, j.Y + 22, dep.Key, j.Key})
				}
			}
		}
	}
}

// TriggerY is the top of trigger chip i; triggers are centered vertically.
func (p *Pipeline) TriggerY(i int) int {
	return (p.Height-len(p.Triggers)*30)/2 + i*30
}

// TriggerMid is where trigger edges leave from.
func (p *Pipeline) TriggerMid() int { return p.Height / 2 }

// attachRun copies the latest run's timings onto the jobs, by display name.
func (p *Pipeline) attachRun(run *WorkflowRun) {
	if run == nil {
		return
	}
	p.Run = run
	for _, col := range p.Columns {
		for _, j := range col.Jobs {
			if r, ok := run.Jobs[j.Name]; ok {
				j.Seconds, j.Conclusion = r.Seconds, r.Conclusion
			}
		}
	}
}

// TriggerW is the width of the trigger chips on the left of a pipeline.
const TriggerW = 236

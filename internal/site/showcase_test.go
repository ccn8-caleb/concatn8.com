package site

import (
	"os"
	"slices"
	"testing"
)

func TestParseCFNDependencies(t *testing.T) {
	b, err := os.ReadFile("../../content/showcases/vpc-network.yml")
	if err != nil {
		t.Fatal(err)
	}
	st, err := parseCFN(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Resources) != 21 {
		t.Fatalf("got %d resources, want 21", len(st.Resources))
	}
	by := map[string]*CFNResource{}
	for _, r := range st.Resources {
		by[r.ID] = r
	}
	// !GetAtt, !Ref and DependsOn all count; parameters don't.
	if got := by["NatGateway"].Deps; !slices.Equal(got, []string{"NatGatewayEIP", "PublicSubnetA"}) {
		t.Errorf("NatGateway deps = %v", got)
	}
	if got := by["NatGatewayEIP"].Deps; !slices.Equal(got, []string{"InternetGatewayAttachment"}) {
		t.Errorf("NatGatewayEIP deps = %v (DependsOn)", got)
	}
	if got := by["VPCBaseNetwork"].Deps; len(got) != 0 {
		t.Errorf("VPC should depend on nothing (only parameters), got %v", got)
	}
	// Timeline: nothing starts before what it depends on has finished.
	for _, r := range st.Resources {
		for _, d := range r.Deps {
			if r.Start < by[d].End {
				t.Errorf("%s starts at %d, before %s ends at %d", r.ID, r.Start, d, by[d].End)
			}
		}
	}
	if last := by["PrivateDefaultRoute"]; last.End != st.Duration {
		t.Errorf("the private default route (behind the NAT gateway) should finish last: %d vs %d", last.End, st.Duration)
	}
	if len(st.Events) != 2*len(st.Resources) {
		t.Errorf("want an in-progress and a complete event per resource, got %d", len(st.Events))
	}
}

func TestParseCFNCycle(t *testing.T) {
	_, err := parseCFN([]byte("Resources:\n  A: {Type: X, DependsOn: B}\n  B: {Type: X, DependsOn: A}\n"))
	if err == nil {
		t.Error("want an error for a dependency cycle")
	}
}

func TestParseGitHubActions(t *testing.T) {
	b, err := os.ReadFile("../../.github/workflows/pages.yml")
	if err != nil {
		t.Fatal(err)
	}
	p, err := parsePipeline(".github/workflows/pages.yml", b)
	if err != nil {
		t.Fatal(err)
	}
	var cols [][]string
	for _, c := range p.Columns {
		var names []string
		for _, j := range c.Jobs {
			names = append(names, j.Key)
		}
		cols = append(cols, names)
	}
	if want := [][]string{{"check"}, {"build"}, {"deploy"}}; !slices.EqualFunc(cols, want, slices.Equal) {
		t.Errorf("columns = %v, want %v", cols, want)
	}
	if got := p.Columns[1].Jobs[0].When; got != "master only, not on PRs" {
		t.Errorf("build condition = %q", got)
	}
	if !slices.Contains(p.Triggers, "push: master, development") {
		t.Errorf("triggers = %v", p.Triggers)
	}
}

func TestParseGitLabCI(t *testing.T) {
	src := `stages: [build, test, deploy]
variables: {GO_VERSION: "1.27"}
.base: {image: golang}
compile:
  stage: build
  script: [go build ./...]
unit:
  stage: test
  script: [go test ./...]
lint:
  stage: test
  needs: []
  script: [golangci-lint run]
release:
  stage: deploy
  needs: [compile, unit]
  rules: [{if: '$CI_COMMIT_BRANCH == "main"'}]
  environment: production
  script: [./deploy.sh]
`
	p, err := parsePipeline(".gitlab-ci.yml", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Columns) != 3 || p.Columns[1].Title != "test" || len(p.Columns[1].Jobs) != 2 {
		t.Fatalf("columns = %+v", p.Columns)
	}
	unit, lint, release := p.Columns[1].Jobs[0], p.Columns[1].Jobs[1], p.Columns[2].Jobs[0]
	if !slices.Equal(unit.Needs, []string{"compile"}) {
		t.Errorf("without needs, unit waits for the whole build stage: %v", unit.Needs)
	}
	if len(lint.Needs) != 0 {
		t.Errorf("needs: [] starts lint right away: %v", lint.Needs)
	}
	if !slices.Equal(release.Needs, []string{"compile", "unit"}) || release.When == "" || release.Steps[0] != "environment: production" {
		t.Errorf("release = %+v", release)
	}
}

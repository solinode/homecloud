package elb

import (
	"fmt"
	"testing"
	"time"

	docker "github.com/fsouza/go-dockerclient"

	"github.com/homecloudhq/homecloud/cli/internal/awsapi/awstest"
	"github.com/homecloudhq/homecloud/cli/internal/core"
	"github.com/homecloudhq/homecloud/cli/internal/dockertest"
	"github.com/homecloudhq/homecloud/cli/internal/runtime"
	"github.com/homecloudhq/homecloud/cli/internal/store"
	"github.com/homecloudhq/homecloud/cli/internal/svc/vpc"
)

// Terraform deletes the listener and then the load balancer. The first call
// recreates the container in the background; the delete must not leave that
// container behind, whatever step the recreation is at.
func TestDeleteWhileRecreating(t *testing.T) {
	h := awstest.New(t)
	h.Env.Docker = dockertest.Start(t)
	v := vpc.New(h.Env)
	dockertest.DefaultVPC(t, v.EnsureDefault)
	s := New(h.Env, v)
	for i := 0; i < 40; i++ {
		name := fmt.Sprintf("del%d", i)
		if _, err := s.createLBIn(lbInput{Name: name, Scheme: "internal"}); err != nil {
			t.Fatal(err)
		}
		for deadline := time.Now().Add(time.Minute); ; time.Sleep(10 * time.Millisecond) {
			if lb, _ := store.Get[LoadBalancer](h.Env.Store, cLBs, name); lb.State == "active" {
				break
			} else if lb.State == "failed" || time.Now().After(deadline) {
				t.Fatalf("%s: %s %s", name, lb.State, lb.StateReason)
			}
		}
		if _, err := s.changeListeners(name, true, func(*LoadBalancer) error { return nil }); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Duration(i) * 10 * time.Millisecond)
		if err := s.deleteLBIn(name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	time.Sleep(200 * time.Millisecond) // let the last recreation take the lock
	s.pmu.Lock()
	defer s.pmu.Unlock()
	left, err := h.Env.Docker.C.ListContainers(docker.ListContainersOptions{All: true, Filters: map[string][]string{
		"label": {core.LabelAccount + "=" + runtime.Account, core.LabelService + "=elb"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range left {
		t.Errorf("container %v (%s) outlived its load balancer", c.Names, c.State)
	}
}

// A delete the server did not finish (it stopped half way) is finished on start.
func TestRecoverFinishesDelete(t *testing.T) {
	h := awstest.New(t)
	h.Env.Docker = dockertest.Start(t)
	s := New(h.Env, vpc.New(h.Env))
	if err := store.Put(h.Env.Store, cLBs, "web", LoadBalancer{Name: "web", State: stateDeleting}); err != nil {
		t.Fatal(err)
	}
	s.Recover()
	if store.Has(h.Env.Store, cLBs, "web") {
		t.Fatal("the load balancer is still there")
	}
}

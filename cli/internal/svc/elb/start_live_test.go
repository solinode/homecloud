package elb

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/homecloudhq/homecloud/cli/internal/awsapi/awstest"
	"github.com/homecloudhq/homecloud/cli/internal/dockertest"
	"github.com/homecloudhq/homecloud/cli/internal/store"
	"github.com/homecloudhq/homecloud/cli/internal/svc/vpc"
)

// A load balancer is active only once nginx has read its configuration. Before
// that, the reload that follows (or a client's next change) could replace the
// files while nginx was reading them: nginx exited, and the load balancer was
// reported failed until Docker restarted it.
func TestActiveMeansServing(t *testing.T) {
	h := awstest.New(t)
	d := dockertest.Start(t)
	h.Env.Docker = d
	v := vpc.New(h.Env)
	dockertest.DefaultVPC(t, v.EnsureDefault)
	s := New(h.Env, v)
	const name, rounds = "serving", 5
	// nginx takes a while to read a long configuration, which makes "active too
	// early" visible on a fast machine as well.
	ok := &FixedResponseConfig{StatusCode: "200", ContentType: "text/plain", MessageBody: "ok"}
	rules := make([]Rule, 20000)
	for i := range rules {
		rules[i] = Rule{ID: fmt.Sprint(i), Priority: i + 1, PathPrefix: fmt.Sprintf("/p%d", i), Fixed: ok}
	}
	listeners := []Listener{{ID: "http", Port: 80, Protocol: "HTTP", Fixed: ok, Rules: rules}}
	if _, err := s.createLBIn(lbInput{Name: name, Scheme: "internal"}); err != nil {
		t.Fatal(err)
	}
	for i := range rounds {
		var lb LoadBalancer
		for deadline := time.Now().Add(time.Minute); ; time.Sleep(time.Millisecond) {
			lb, _ = store.Get[LoadBalancer](h.Env.Store, cLBs, name)
			if lb.State == "active" {
				break
			}
			if lb.State == "failed" || time.Now().After(deadline) {
				t.Fatalf("%s %s", lb.State, lb.StateReason)
			}
		}
		res, err := d.Exec(context.Background(), lb.ContainerID, []string{"test", "-s", "/var/run/nginx.pid"}, nil)
		if err != nil || res.ExitCode != 0 {
			t.Errorf("round %d: active before nginx was serving (%v)", i, err)
		}
		s.pmu.Lock() // wait for the reload at the end of provisioning
		s.pmu.Unlock()
		if c, err := d.Inspect(lb.ContainerID); err != nil || c.RestartCount > 0 || !c.State.Running {
			t.Errorf("round %d: the container did not keep running: %v %+v", i, err, c)
		}
		if i == rounds-1 {
			break // nothing may be provisioning when the test ends
		}
		if _, err := s.changeListeners(name, true, func(x *LoadBalancer) error { x.Listeners = listeners; return nil }); err != nil {
			t.Fatal(err)
		}
	}
}

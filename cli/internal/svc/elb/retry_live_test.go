package elb

import (
	"testing"
	"time"

	"github.com/homecloudhq/homecloud/cli/internal/awsapi/awstest"
	"github.com/homecloudhq/homecloud/cli/internal/dockertest"
	"github.com/homecloudhq/homecloud/cli/internal/runtime"
	"github.com/homecloudhq/homecloud/cli/internal/store"
	"github.com/homecloudhq/homecloud/cli/internal/svc/vpc"
)

// Adding a listener recreates the container. When Docker refuses for a moment,
// here because the load balancer's address is still taken, the load balancer
// must come up once it no longer does, with its port published.
func TestProvisionTriesAgain(t *testing.T) {
	h := awstest.New(t)
	d := dockertest.Start(t)
	h.Env.Docker = d
	v := vpc.New(h.Env)
	dockertest.DefaultVPC(t, v.EnsureDefault)
	s := New(h.Env, v)
	const name = "again"
	state := func(ok func(LoadBalancer) bool) LoadBalancer {
		t.Helper()
		for deadline := time.Now().Add(40 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			lb, _ := store.Get[LoadBalancer](h.Env.Store, cLBs, name)
			if ok(lb) {
				return lb
			}
			if lb.State == "failed" || time.Now().After(deadline) {
				t.Fatalf("%s %s", lb.State, lb.StateReason)
			}
		}
	}
	if _, err := s.createLBIn(lbInput{Name: name, Scheme: "internet-facing"}); err != nil {
		t.Fatal(err)
	}
	lb := state(func(lb LoadBalancer) bool { return lb.State == "active" })
	s.pmu.Lock() // let the reload at the end of provisioning finish
	net, err := v.GetVPC(lb.VpcID)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Remove(lb.ContainerID); err != nil {
		t.Fatal(err)
	}
	squatter, err := d.Run(t.Context(), runtime.RunSpec{Name: "hc-test-squatter-" + runtime.Account, Image: lbImg, Labels: runtime.Labels("elb", "squatter", nil),
		Network: net.Network, IP: lb.PrivateIP, Start: true})
	s.pmu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.changeListeners(name, true, func(x *LoadBalancer) error {
		x.Listeners = []Listener{{ID: "http", Port: 80, Protocol: "HTTP", Fixed: &FixedResponseConfig{StatusCode: "200", ContentType: "text/plain", MessageBody: "ok"}}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	state(func(lb LoadBalancer) bool { return lb.State == "provisioning" && lb.StateReason != "" })
	if err := d.Remove(squatter); err != nil {
		t.Fatal(err)
	}
	lb = state(func(lb LoadBalancer) bool { return lb.State == "active" })
	if lb.PublicPorts["80/tcp"] == 0 || lb.StateReason != "" {
		t.Fatalf("active, but ports %v, reason %q", lb.PublicPorts, lb.StateReason)
	}
}

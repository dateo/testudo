package update

import "testing"

func TestTurnOneAtATime(t *testing.T) {
	ms := []Member{
		{ID: "a", Build: "1.0.0", InGroup: true, Healthy: true, Leader: true},
		{ID: "b", Build: "1.0.0", InGroup: true, Healthy: true, Preferred: true},
		{ID: "c", Build: "1.0.0", InGroup: true, Healthy: true},
	}
	may := func(id string) bool { ok, _ := Turn(id, ms, "1.1.0"); return ok }
	if !may("c") || may("b") || may("a") {
		t.Fatal("the standby goes first, alone")
	}
	ms[2].Build = "1.1.0"
	if !may("b") || may("a") {
		t.Fatal("then the preferred node")
	}
	ms[1].Healthy = false
	if may("a") {
		t.Fatal("the leader went while b was not healthy")
	}
	ms[1].Build, ms[1].Healthy = "1.1.0", true
	if !may("a") {
		t.Fatal("the leader goes last")
	}
	if ok, _ := Turn("x", ms, "1.1.0"); ok {
		t.Fatal("not a member")
	}
	if ok, _ := Turn("x", nil, "1.1.0"); !ok {
		t.Fatal("a node outside a cluster may")
	}
}

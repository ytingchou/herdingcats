package core

// Pi process prewarm pool (v0.26.0).
//
// Spawning `pi --mode rpc` per task pays process + provider setup on
// every message. The pool keeps idle Pi RPC processes keyed by
// binary+provider+model+workdir+session-name and checks one out per
// run. The session name (herdingcats-<bot>) is part of the key on
// purpose: a Pi RPC process retains its conversation, so reuse is
// only ever for the same Bot in the same workdir — never across Bots
// (context/persona leak) and never for temporary chats (NoPool).
//
// Safety rules:
//   - A session is returned to the pool ONLY after a clean agent_end
//     with no error. Error, cancel, timeout, EOF, or incomplete
//     (plan-only) runs close the process; it is never reused.
//   - Checkout health-checks (process alive) and expires idle
//     sessions (default 5 minutes); unhealthy/expired = discard +
//     fresh spawn fallback.
//   - HERDINGCATS_PI_POOL=0 disables; default 1 = at most 1 idle
//     process per key (total idle bounded at 4x that). Larger values
//     allow more idle per key and prewarm the cheap model too.
//   - Prewarm happens on web start (assistant Bot, main model) in the
//     background; failure to prewarm is silent and the first task
//     simply spawns as before. Real Pi reuse is live-unverified in
//     this environment (fake Pi fixture tested).

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

func piPoolSize() int {
	v := os.Getenv("HERDINGCATS_PI_POOL")
	if v == "" {
		return 1
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 1
	}
	if n > 8 {
		n = 8
	}
	return n
}

func piPoolIdleTTL() time.Duration {
	if v := os.Getenv("HERDINGCATS_PI_POOL_IDLE_SEC"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 5 * time.Minute
}

type piPoolKey struct {
	binary   string
	provider string
	model    string
	workdir  string
	name     string
}

type piPool struct {
	mu        sync.Mutex
	idle      map[piPoolKey][]*piRPCSession
	hits      int
	misses    int
	returns   int
	discards  int
	prewarmed int
}

var globalPiPool = &piPool{idle: map[piPoolKey][]*piRPCSession{}}

func (p *piPool) checkout(key piPoolKey) *piRPCSession {
	if piPoolSize() == 0 {
		return nil
	}
	now := time.Now()
	ttl := piPoolIdleTTL()
	p.mu.Lock()
	list := p.idle[key]
	var sess *piRPCSession
	for len(list) > 0 {
		sess = list[len(list)-1]
		list = list[:len(list)-1]
		if now.Sub(sess.lastUsed) > ttl || !sess.healthy() {
			p.discards++
			go sess.close()
			sess = nil
			continue
		}
		break
	}
	p.idle[key] = list
	if sess != nil {
		p.hits++
	} else {
		p.misses++
	}
	p.mu.Unlock()
	return sess
}

func (p *piPool) checkin(sess *piRPCSession) {
	size := piPoolSize()
	if size == 0 || sess == nil || !sess.healthy() {
		if sess != nil {
			sess.close()
		}
		return
	}
	sess.lastUsed = time.Now()
	p.mu.Lock()
	total := 0
	for _, l := range p.idle {
		total += len(l)
	}
	if len(p.idle[sess.key]) >= size || total >= size*4 {
		p.mu.Unlock()
		sess.close()
		return
	}
	p.idle[sess.key] = append(p.idle[sess.key], sess)
	p.returns++
	p.mu.Unlock()
}

func (p *piPool) closeAll() {
	p.mu.Lock()
	var all []*piRPCSession
	for k, l := range p.idle {
		all = append(all, l...)
		delete(p.idle, k)
	}
	p.mu.Unlock()
	for _, s := range all {
		s.close()
	}
}

func piPoolStats() map[string]any {
	size := piPoolSize()
	p := globalPiPool
	p.mu.Lock()
	idle := 0
	for _, l := range p.idle {
		idle += len(l)
	}
	stats := map[string]any{
		"enabled": size > 0, "size_per_key": size, "idle": idle,
		"hits": p.hits, "misses": p.misses, "returns": p.returns,
		"discards": p.discards, "prewarmed": p.prewarmed,
		"idle_ttl_seconds": int(piPoolIdleTTL().Seconds()),
	}
	p.mu.Unlock()
	if size == 0 {
		stats["summary"] = "已停用（HERDINGCATS_PI_POOL=0）"
	} else {
		stats["summary"] = fmt.Sprintf("啟用（每 key 最多 %d 個 idle，目前 %d 個，命中 %d / 未命中 %d）",
			size, idle, stats["hits"], stats["misses"])
	}
	return stats
}

// prewarmPiPool spawns idle Pi process(es) for the assistant Bot so
// the first web message skips process startup. Background, best
// effort: any failure just means the first task spawns normally.
func (a *app) prewarmPiPool() {
	size := piPoolSize()
	if size == 0 {
		return
	}
	status := a.piStatus(nil)
	if !status.Installed || status.Demo || status.Path == "" {
		return
	}
	workdir := ""
	if proj := a.currentProject(); proj != nil {
		workdir = proj.Path
	} else if cwd, err := os.Getwd(); err == nil {
		workdir = cwd
	}
	source, selProvider, selModel, cheapProvider, cheapModel, _, useDefault := a.effectiveSelection()
	type pm struct{ provider, model string }
	var targets []pm
	if source != "" && !useDefault && selModel != "" {
		targets = append(targets, pm{selProvider, selModel})
		if size >= 2 && cheapModel != "" && cheapModel != selModel {
			targets = append(targets, pm{cheapProvider, cheapModel})
		}
	} else {
		targets = append(targets, pm{"", ""}) // Pi defaults
	}
	for _, t := range targets {
		// Match runRuntimeStream's provider/model encoding exactly,
		// or the prewarmed key would never be checked out.
		modelRef := t.model
		if source == "existing-pi" && t.provider != "" && t.model != "" {
			modelRef = t.provider + "/" + t.model
		}
		provider, piModel := a.piProviderModel(modelRef)
		key := piPoolKey{binary: status.Path, provider: provider, model: piModel,
			workdir: workdir, name: "herdingcats-assistant"}
		globalPiPool.mu.Lock()
		warm := len(globalPiPool.idle[key]) > 0
		globalPiPool.mu.Unlock()
		if warm {
			continue // already warm
		}
		args := piRPCArgs(provider, piModel, key.name, false)
		sess, err := startPiSession(status.Path, args, workdir, key)
		if err != nil {
			continue
		}
		globalPiPool.mu.Lock()
		globalPiPool.prewarmed++
		globalPiPool.mu.Unlock()
		globalPiPool.checkin(sess)
	}
}

func piRPCArgs(provider, model, name string, noSession bool) []string {
	args := []string{"--mode", "rpc"}
	if provider != "" {
		args = append(args, "--provider", provider)
	}
	if model != "" && model != "inherit" {
		args = append(args, "--model", model)
	}
	if name != "" {
		args = append(args, "--name", name)
	}
	if noSession {
		args = append(args, "--no-session")
	}
	return args
}

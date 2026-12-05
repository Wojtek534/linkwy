package static

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// A controlled event target and clock exercise the actual shipped script without waiting six seconds.
func TestToast_PointerAndFocusHoldIndependently(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node is unavailable")
	}
	script, err := Files.ReadFile("js/toast.js")
	require.NoError(t, err)
	const probe = `const vm=require('node:vm');const fs=require('node:fs');const assert=require('node:assert/strict');
 const source=fs.readFileSync(0,'utf8');
 for (const order of ['pointer-first','focus-first','inside']) {
  const timers=new Map();let next=0;
  class Element {constructor(){this.handlers={};this.hidden=false;this.removed=false;}querySelector(s){return s.includes('action')?action:null;}addEventListener(e,fn){this.handlers[e]=fn;}contains(n){return n===action||n===second;}remove(){this.removed=true;}}
  const toast=new Element(),action=new Element(),second=new Element();
  vm.runInNewContext(source,{HTMLElement:Element,Node:Element,document:{body:{addEventListener(){}},querySelectorAll(){return [toast];}},setTimeout(fn,ms){assert.equal(ms,6000);timers.set(++next,fn);return next;},clearTimeout(id){timers.delete(id);}});
  const event=(name,relatedTarget=null)=>toast.handlers[name]({relatedTarget});
  assert.equal(timers.size,1);
  if(order==='pointer-first'){event('pointerenter');event('focusin');event('pointerleave');assert.equal(timers.size,0);event('focusout');}
  if(order==='focus-first'){event('focusin');event('pointerenter');event('focusout');assert.equal(timers.size,0);event('pointerleave');}
  if(order==='inside'){event('focusin');event('focusout',second);assert.equal(timers.size,0);event('focusin');event('focusout');}
  assert.equal(timers.size,1);for(const fn of timers.values())fn();assert.equal(toast.removed,true);
 }`
	cmd := exec.CommandContext(t.Context(), node, "-e", probe)
	cmd.Stdin = strings.NewReader(string(script))
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, string(output))
}

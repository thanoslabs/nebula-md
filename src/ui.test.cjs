const assert = require('node:assert/strict');
const vm = require('node:vm');
const fs = require('node:fs');
const ui = {};
vm.runInNewContext(fs.readFileSync(__dirname + '/ui.js', 'utf8'), ui);
const note = {title:'Split Keyboards', tags:['Hardware'], content:'quiet switches'};
const score = text => ui.searchScore(note, ui.parseSearch(text));
assert.equal(score('keyboards'), 10);
assert.equal(score('tags:keyboards'), 0);
assert.equal(score('title:keyboards'), 1);
assert.equal(score('title:hardware'), 0);
assert.equal(score('tags:hard'), 0);
assert.equal(score('TAGS:hardware title:"Split keyboards" quiet switches'), 1);
assert.equal(score('tags:hardware loud'), 0);
assert.equal(ui.tagColor('Hardware'), ui.tagColor('hardware'));

vm.runInNewContext(fs.readFileSync(__dirname + '/related.js', 'utf8'), ui);
const center = {id:'root', tags:['Keys']};
const pages = [center, {id:'b',tags:['keys']}, {id:'a',tags:['KEYS','keys']},
    {id:'direct'}, {id:'indirect'}, {id:'stub',stub:true}, {id:'other'}];
const neighbors = {root:new Set(['direct','stub']), direct:new Set(['root']),
    a:new Set(), b:new Set(), indirect:new Set(['direct']), other:new Set()};
const ids = n => Array.from(ui.rankRelated(center,pages,neighbors,n), p => p.id);
assert.deepEqual(ids(2), ['direct','a']);
assert.deepEqual(ids(10), ['direct','a','b','indirect']);
assert.equal(ui.rankRelated({id:'other'},pages,neighbors,5).length,0);

vm.runInNewContext(fs.readFileSync(__dirname + '/clusters.js', 'utf8'), ui);
const grouped = ui.clusterGroups([{tags:['Keys']},{tags:['keys']},{tags:['other','keys']},{}]);
assert.equal(grouped.get('keys').length,2);
assert.equal(grouped.size,1);
const food = [{tags:['Food','Reviews']},{tags:['food/reviews']},
    {tags:['food','recipes']},{tags:['food','recipes']},{tags:['tech','reviews']}];
assert.equal(ui.clusterGroups(food).get('food').length,4);
const children = ui.clusterGroups(food,1);
assert.equal(children.get('food/reviews').length,2);
assert.equal(children.get('food/recipes').length,2);
assert.equal(children.size,2);
assert.equal(ui.tagColor('Food/Recipes'),ui.tagColor('food'));
assert.equal(ui.tagColor('food/reviews'),ui.tagColor('food'));

// Panning updates the viewport transform only.
let zoomHandler, transform;
const zoom = {
    scaleExtent(bounds) { assert.deepEqual(Array.from(bounds),[0.8,8]); return this; },
    clickDistance() { return this; },
    on(event,handler) { if (event === 'zoom') zoomHandler = handler; return this; }
};
ui.d3 = {zoom: () => zoom};
const svg = {style(){return this;},call(behavior){assert.equal(behavior,zoom);}};
ui.graphZoom(svg,{attr(key,value){ assert.equal(key,'transform'); transform=value; }});
zoomHandler({transform:'translate(30,20)'});
assert.equal(transform,'translate(30,20)');

for (const fit of [0.005, 0.25, 1, 1.25]) {
    assert.deepEqual(Array.from(ui.graphZoomExtent(fit)),[fit * 0.8,8]);
}

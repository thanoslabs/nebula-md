// Find the nearest tagged group inside a terrain contour. Compute only the
// hovered tag's outline, so neighbouring peaks can share a valley.
function clusterPath(n) {
    const [parent, nested] = (n.tags?.[0] || '').toLowerCase().split('/');
    const child = nested || n.tags?.[1]?.toLowerCase();
    return [parent, child && child !== parent ? parent+'/'+child : null];
}

function clusterGroups(nodes,depth = 0) {
    const groups = new Map();
    for (const n of nodes) {
        const tag = clusterPath(n)[depth];
        if (!tag) continue;
        if (!groups.has(tag)) groups.set(tag,[]);
        groups.get(tag).push(n);
    }
    for (const [tag,members] of groups) if (members.length < 2) groups.delete(tag);
    return groups;
}

function clusterHover(svg,layer) {
    const tip = d3.select('body').append('div').attr('class','cluster-tip panel')
        .attr('role','status');
    const area = layer.append('path').attr('fill-rule','evenodd').attr('fill','transparent');
    const outline = layer.append('path').attr('class','cluster-outline').attr('pointer-events','none').attr('fill-opacity',.18)
        .attr('vector-effect','non-scaling-stroke').attr('stroke-width',2);
    let active, tree, groups, children, detailed = false, initialScale = 1;
    const outlines = new Map();
    const reduced = matchMedia('(prefers-reduced-motion: reduce)');
    function fadePrevious() {
        if (!active || reduced.matches) return;
        const previous = outline.node().cloneNode(false);
        layer.node().insertBefore(previous, outline.node());
        previous.animate([{opacity:1},{opacity:0}],{duration:160,easing:'ease-out'})
            .finished.then(() => previous.remove());
        outline.node().animate([{opacity:0},{opacity:1}],{duration:170,easing:'ease-out'});
        tip.node().animate([{opacity:0},{opacity:1}],{duration:150});
    }
    function hide() {
        if (!active) return;
        active = null;
        outline.classed('shown',false);
        tip.classed('shown',false);
    }
    function position(event) {
        const box = tip.node().getBoundingClientRect();
        tip.style('left', Math.max(8,Math.min(innerWidth-box.width-8,event.clientX+16))+'px')
            .style('top',Math.max(8,event.clientY+box.height+20 < innerHeight ?
                event.clientY+14 : event.clientY-box.height-14)+'px');
    }
    function update(contour,transform,nodes) {
        hide();
        tree = null;
        outlines.clear();
        area.attr('transform',transform).attr('d',d3.geoPath()(contour))
            .on('pointermove pointerenter',function(event) {
                if (event.buttons || event.pointerType === 'touch') return;
                if (!tree) {
                    groups = clusterGroups(nodes);
                    children = clusterGroups(nodes,1);
                    tree = d3.quadtree(nodes,n => n.x,n => n.y);
                }
                const [x,y] = d3.pointer(event,layer.node());
                const nearest = tree.find(x,y,110);
                if (!nearest) return hide();
                const [parent,child] = clusterPath(nearest);
                const tag = detailed && children.has(child) ? child : parent;
                const members = children.get(tag) || groups.get(tag);
                if (!members) return hide();
                if (active?.tag === tag && d3.polygonContains(active.ring,[x,y])) return position(event);
                if (!outlines.has(tag)) {
                    if (outlines.size >= 32) outlines.delete(outlines.keys().next().value);
                    outlines.set(tag,tagOutlines(members));
                }
                const ring = outlines.get(tag).find(r => d3.polygonContains(r,[x,y]));
                if (!ring) return hide();
                const count = members.filter(n => d3.polygonContains(ring,[n.x,n.y])).length;
                if (count < 2) return hide();
                fadePrevious();
                active = {tag,ring};
                const color = tagColor(parent);
                outline.classed('shown',true).attr('d',d3.line().curve(d3.curveLinearClosed)(ring)).attr('stroke',color).attr('fill',color);
                tip.text('#'+tag.replace('/', ' → ')+' · '+count+' pages').style('border-color',color).classed('shown',true);
                position(event);
            })
            .on('pointerleave pointerdown',hide);
    }
    svg.on('pointerleave.cluster',hide);
    function refresh(event) {
        if (event?.type !== 'wheel' || !area.on('pointermove')) return;
        if (document.elementFromPoint(event.clientX,event.clientY) === area.node()) {
            area.on('pointermove')(event);
        }
    }
    return {update, refresh, zoom(k, fitting) {
        if (fitting) initialScale = k;
        detailed = k >= initialScale * 1.5;
        hide();
        layer.style('pointer-events', 'fill');
    }};
}

function tagOutlines(members) {
    const [left,right] = d3.extent(members,n => n.x);
    const [top,bottom] = d3.extent(members,n => n.y);
    const scale = Math.min(1,1200/Math.max(right-left,bottom-top));
    const pad = 120;
    const density = d3.contourDensity().x(n => (n.x-left)*scale+pad)
        .y(n => (n.y-top)*scale+pad).bandwidth(Math.max(9,39*scale))
        .size([(right-left)*scale+2*pad,(bottom-top)*scale+2*pad]).contours(members);
    const polygons = density(Math.min(density.max*.15,.00004)).coordinates;
    const expand = p => [(p[0]-pad)/scale+left,(p[1]-pad)/scale+top];
    return polygons.map(p => p[0].map(expand));
}

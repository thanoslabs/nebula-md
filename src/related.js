function rankRelated(focus, pages, neighbors, limit) {
    const tags = new Set((focus.tags || []).map(t => t.toLowerCase()));
    const linked = neighbors[focus.id];
    const matches = [];
    for (const page of pages) {
        if (page.stub || page.id === focus.id) continue;
        const shared = [...new Set((page.tags || []).map(t => t.toLowerCase()))].filter(t => tags.has(t));
        const common = [...neighbors[page.id]].filter(id => linked.has(id)).length;
        const direct = linked.has(page.id);
        const score = (direct ? 4 : 0) + shared.length * 2 + Math.min(common, 3);
        if (score) matches.push({...page, score, shared, common, direct});
    }
    return matches.sort((a,b) => b.score - a.score || a.id.localeCompare(b.id)).slice(0, limit);
}

// Estimate page density in graph coordinates. A bounded raster keeps the
// contour calculation independent of zoom and limits cost on large vaults.
function drawTerrain(layer, nodes, compact = false, clusters) {
    if (!contoursEnabled || !nodes.length) return;
    const [left,right] = d3.extent(nodes, n => n.x);
    const [top,bottom] = d3.extent(nodes, n => n.y);
    const scale = Math.min(1, 1500 / Math.max(right-left, bottom-top));
    const pad = compact ? 75 : 150;
    const density = d3.contourDensity()
        .x(n => (n.x-left)*scale + pad)
        .y(n => (n.y-top)*scale + pad)
        .size([(right-left)*scale + 2*pad, (bottom-top)*scale + 2*pad])
        .cellSize(compact ? 2 : 4).bandwidth(compact ? 24 : Math.max(12, 46*scale)).contours(nodes);
    const count = compact ? 8 : 12;
    const levels = d3.range(1,count).map(i => density(density.max * Math.pow(i/count, 1.55)));
    const transform = 'translate('+(left-pad/scale)+','+(top-pad/scale)+') scale('+1/scale+')';
    clusters?.update(levels[0], transform, nodes);
    layer.attr('transform',transform)
        .selectAll('path').data(levels).join('path')
        .attr('d',d3.geoPath()).attr('fill','var(--link)').attr('fill-opacity',.022)
        .attr('stroke','var(--link)').attr('stroke-opacity',(_,i) => i%3 === 0 ? .42 : .22)
        .attr('stroke-width',(_,i) => i%3 === 0 ? 1.1 : .75)
        .attr('vector-effect','non-scaling-stroke');
}

// D3's active count excludes the gesture currently starting or ending.
// Keep the previous terrain until the last pointer releases its node.
function terrainUpdates(redraw, interval) {
    let dragging = false;
    let last = -Infinity;
    function refresh() {
        if (dragging) return;
        redraw();
        last = performance.now();
    }
    return {
        get dragging() { return dragging; },
        start() { dragging = true; },
        end(event) {
            dragging = event.active > 0;
            if (!dragging) refresh();
        },
        tick() {
            if (!dragging && performance.now() - last >= interval) refresh();
        },
        refresh
    };
}

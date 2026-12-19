function drawLocalGraph(container, data) {
    const pageId = data.currentHref.replace(/\.html$/, '');
    const center = {...data, id:pageId, title:document.title.slice(0, -(window.siteName.length + 3)), current:true, fx:0, fy:0};
    const nodes = [center, ...data.local];
    const others = nodes.slice(1);
    const groups = d3.group(others,n => n.tags?.[0]?.toLowerCase() || n.id);
    const radius = Math.max(74, Math.sqrt(others.length)*29);
    let index = 0;
    for (const group of groups.values()) {
        const angle = 2*Math.PI*(index+group.length/2)/others.length;
        for (const n of group) {
            const start = 2*Math.PI*(index++ + .5)/others.length;
            n.x = radius*Math.cos(start);
            n.y = radius*Math.sin(start);
            n.tx = radius*Math.cos(angle);
            n.ty = radius*Math.sin(angle);
        }
    }
    const size = 2*(radius+60);
    const svg = d3.select(container).append('svg').attr('width','100%').attr('height','100%')
        .attr('viewBox',[-size/2,-size/2,size,size].join(' '));
    arrowMarker(svg);
    const terrain = svg.append('g').style('pointer-events','none');
    const lines = svg.append('g').selectAll('line').data(others).join('line')
        .attr('stroke','var(--link)').attr('stroke-opacity',n => n.inferred ? .4 : .8)
        .attr('marker-end',n => n.inferred ? null : 'url(#note-arrow)')
        .attr('stroke-dasharray',n => n.inferred ? '3 4' : null);
    const node = svg.append('g').selectAll('g').data(nodes).join('g')
        .attr('class',n => n.current ? 'node current' : 'node')
        .style('cursor',n => n.stub || n.current ? 'default' : 'pointer')
        .on('click',(event,n) => { if (!n.current && !n.stub) location.href = n.href; })
        .on('mouseenter',(_,n) => {
            lines.attr('stroke-width',d => d === n ? 2.5 : 1);
            node.classed('dimmed',d => !n.current && !d.current && d !== n);
        })
        .on('mouseleave',() => { lines.attr('stroke-width',1); node.classed('dimmed',false); });
    node.append('circle').attr('r',n => n.current ? 16 : 10)
        .style('fill',n => 'var(--tag-color, var('+(n.current ? '--accent' : '--graph-node')+'))');
    decorateNodes(node);
    node.attr('data-preview', n => n.current || n.stub ? null : n.href);
    const captions = node.append('text').attr('class','caption').attr('text-anchor','middle')
        .attr('dy',n => n.current ? 31 : 24)
        .text(n => n.title.length > 15 ? n.title.slice(0,14)+'…' : n.title);
    // Constrain labels to the space between adjacent markers and the frame.
    function fitLabels() {
        const rows = nodes.slice().sort((a,b) => a.x-b.x);
        for (const n of rows) n.room = size/2-Math.abs(n.x)-4;
        for (let i=0; i<rows.length; i++) {
            const a = rows[i];
            for (let j=i+1; j<rows.length && rows[j].x-a.x<110; j++) {
                const b = rows[j];
                if (Math.abs(a.y-b.y)>14) continue;
                const half = (b.x-a.x)/2-2;
                a.room = Math.min(a.room,half);
                b.room = Math.min(b.room,half);
            }
        }
        captions.each(function(n) {
            const chars = Array.from(n.title);
            this.textContent = n.title;
            if (this.getComputedTextLength() > 2*n.room) {
                const count = Math.floor((2*n.room-11)/6);
                this.textContent = count < 2 ? '' : chars.slice(0,count).join('')+'…';
            }
        });
    }
    const sim = d3.forceSimulation(nodes)
        .force('ring',d3.forceRadial(n => n.current ? 0 : radius*(n.inferred ? 1.08 : .87),0,0).strength(.75))
        .force('x',d3.forceX(n => n.tx || 0).strength(.28))
        .force('y',d3.forceY(n => n.ty || 0).strength(.28))
        .force('charge',d3.forceManyBody().strength(-150))
        .force('collision',d3.forceCollide(n => n.current ? 39 : 27));
    const terrainSchedule = terrainUpdates(() => drawTerrain(terrain,nodes,true),180);
    node.filter(n => !n.current).call(d3.drag()
        .on('start',e => {
            terrainSchedule.start();
            if (!e.active) sim.alphaTarget(.25).restart();
        })
        .on('drag',(e,n) => {
            const bound = size/2-25;
            n.fx = Math.max(-bound,Math.min(bound,e.x));
            n.fy = Math.max(-bound,Math.min(bound,e.y));
        })
        .on('end',(e,n) => {
            n.fx = n.fy = null;
            if (!e.active) sim.alphaTarget(0);
            terrainSchedule.end(e);
        }));
    function render() {
        lines.each(function(n) {
            if (n.incoming) arrowLine(this,n,center,16);
            else arrowLine(this,center,n,10);
        });
        node.attr('transform',n => 'translate('+n.x+','+n.y+')');
        terrainSchedule.tick();
    }
    sim.tick(65).on('tick',render).on('end',terrainSchedule.refresh);
    fitLabels();
    sim.on('end.labels',fitLabels);
    render();
}

// The viewer and article bundle both run from the graph directory.
function enablePreviews(root) {
    const cache = new Map();
    const card = document.createElement('aside');
    card.className = 'note-preview';
    card.setAttribute('role','tooltip');
    document.body.append(card);
    let timer, request, active;
    function hide() {
        clearTimeout(timer);
        request?.abort();
        active = null;
        card.classList.remove('shown');
    }
    async function read(url,signal) {
        if (cache.has(url)) return cache.get(url);
        const response = await fetch(url,{signal,mode:'same-origin'});
        if (!response.ok || !response.headers.get('content-type')?.includes('text/html')) return;
        // Template contents stay inert. Only plain text reaches the live document.
        const template = document.createElement('template');
        template.innerHTML = await response.text();
        const doc = template.content;
        const body = doc.querySelector('main .markdown-body');
        if (!body) return;
        body.querySelectorAll('script, style, pre, iframe, svg').forEach(el => el.remove());
        const text = body.textContent.replace(/\s+/g,' ').trim();
        const data = {
            title:doc.querySelector('main h1')?.textContent,
            meta:[...doc.querySelectorAll('.page-meta span, .tags .tag')].map(t => t.textContent.trim()).filter(Boolean).join(' · '),
            text:text.length > 190 ? text.slice(0,187).replace(/\s+\S*$/,'')+'…' : text
        };
        if (cache.size >= 40) cache.delete(cache.keys().next().value);
        cache.set(url,data);
        return data;
    }
    function position(el) {
        const box = el.getBoundingClientRect();
        card.classList.add('shown');
        card.style.left = Math.max(8,Math.min(innerWidth-card.offsetWidth-8,box.left))+'px';
        const below = box.bottom+10;
        card.style.top = Math.max(8,below+card.offsetHeight < innerHeight ? below : box.top-card.offsetHeight-10)+'px';
    }
    function showNode(el) {
        const {title,tags} = d3.select(el).datum();
        card.replaceChildren();
        const heading = document.createElement('strong');
        heading.textContent = title;
        card.append(heading);
        if (tags?.length) {
            const list = document.createElement('div');
            list.className = 'preview-tags';
            for (const tag of tags) {
                const badge = document.createElement('span');
                badge.textContent = tag;
                badge.style.setProperty('--badge',tagColor(tag));
                list.append(badge);
            }
            card.append(list);
        }
        position(el);
    }
    function show(e) {
        if (e.pointerType === 'touch' || e.buttons) return;
        const el = e.target.closest('a[href], [data-note-node]');
        if (!el || el.closest('dialog') || el === active || el.hasAttribute('download')) return;
        if (el.hasAttribute('data-note-node')) {
            hide();
            active = el;
            timer = setTimeout(() => showNode(el),160);
            return;
        }
        const path = el.getAttribute('href');
        if (!path || path.startsWith('#')) return;
        const url = new URL(path,document.baseURI);
        if (!/^https?:$/.test(url.protocol) || url.origin !== location.origin ||
            !url.pathname.startsWith(root.pathname) || url.pathname === location.pathname ||
            url.search || /\.[^/]+$/.test(url.pathname) && !/\.html$/i.test(url.pathname)) return;
        url.hash = '';
        hide();
        active = el;
        timer = setTimeout(async () => {
            const controller = request = new AbortController();
            try {
                const data = await read(url.href,controller.signal);
                if (!data || active !== el || controller.signal.aborted) return;
                card.replaceChildren();
                for (const [tag,value] of [['strong',data.title],['small',data.meta],['p',data.text]]) {
                    if (value) {
                        const item = document.createElement(tag);
                        item.textContent = value;
                        card.append(item);
                    }
                }
                position(el);
            } catch { /* Missing previews never block navigation. */ }
        },280);
    }
    function leave(e) {
        if (active?.contains(e.target) && !active.contains(e.relatedTarget)) hide();
    }
    document.addEventListener('pointerover',show);
    document.addEventListener('focusin',show);
    document.addEventListener('pointerout',leave);
    document.addEventListener('focusout',leave);
    document.addEventListener('keydown',e => { if (e.key === 'Escape') hide(); });
    for (const event of ['scroll','pointerdown','wheel','resize']) window.addEventListener(event,hide,true);
}

function arrowMarker(svg) {
    const marker = svg.append('defs').append('marker').attr('id','note-arrow')
        .attr('viewBox','0 0 8 8').attr('refX',8).attr('refY',4)
        .attr('markerUnits','userSpaceOnUse').attr('markerWidth',8).attr('markerHeight',8)
        .attr('orient','auto');
    marker.append('path').attr('d','M0,0 L8,4 L0,8 L2,4 Z').attr('fill','var(--link)');
}

// Stop at the target circle so the arrowhead remains visible.
function arrowLine(line,from,to,radius) {
    const dx = to.x-from.x, dy = to.y-from.y;
    const fraction = Math.max(0,1-(radius+2)/(Math.hypot(dx,dy)||1));
    line.setAttribute('x1',from.x);
    line.setAttribute('y1',from.y);
    line.setAttribute('x2',from.x+dx*fraction);
    line.setAttribute('y2',from.y+dy*fraction);
}

enablePreviews(new URL('../',document.currentScript.src));
// Mobile nav drawer (toggle + scrim + Escape)
    (function() {
        var navToggle = document.getElementById('mobile-nav-toggle');
        var sidebarNav = document.querySelector('.sidebar-nav');
        var scrim = document.getElementById('nav-scrim');
        if (!navToggle || !sidebarNav) return;
        function setNav(open) {
            sidebarNav.classList.toggle('open', open);
            if (scrim) scrim.classList.toggle('open', open);
            navToggle.setAttribute('aria-expanded', open ? 'true' : 'false');
        }
        navToggle.addEventListener('click', function() { setNav(!sidebarNav.classList.contains('open')); });
        if (scrim) scrim.addEventListener('click', function() { setNav(false); });
        sidebarNav.addEventListener('click', function(e) { if (e.target.closest('a')) setNav(false); });
        document.addEventListener('keydown', function(e) { if (e.key === 'Escape') setNav(false); });
    })();
    // Show the platform-correct search shortcut hint
    (function() {
        var hint = document.getElementById('search-hint');
        if (hint && !/Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent)) hint.textContent = 'Ctrl K';
    })();


document.querySelectorAll('.tags .tag').forEach(el => el.style.setProperty('--tag-color', tagColor(el.textContent)));
// ---- Nav: render immediately ----
(function() {
    function escHtml(s) { return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;'); }
    const deferredFolders = new Map();
    window.toggleNavFolder = function(el) {
        var children = el.nextElementSibling;
        var icon = el.querySelector('.icon');
        var fid = children.id;
        if (deferredFolders.has(fid)) {
            children.innerHTML = buildNavHTML(deferredFolders.get(fid),fid);
            deferredFolders.delete(fid);
        }
        children.classList.toggle('open');
        icon.classList.toggle('open');
        var expanded = getExpandedFolders();
        if (children.classList.contains('open')) {
            if (expanded.indexOf(fid) < 0) expanded.push(fid);
        } else {
            expanded = expanded.filter(function(f) { return f !== fid; });
        }
        saveExpandedFolders(expanded);
    };
    var CHEVRON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 6 15 12 9 18"/></svg>';
    var currentHref = (window.pageGraphData && window.pageGraphData.currentHref) || '';
    // A folder holding the current page starts expanded, so landing on a nested
    // page always shows where you are instead of a wall of collapsed folders.
    function holdsCurrent(node) {
        if (!currentHref) return false;
        if (node.href) return node.href === currentHref;
        if (node.indexHref === currentHref) return true;
        if (!node.children) return false;
        for (var i = 0; i < node.children.length; i++) { if (holdsCurrent(node.children[i])) return true; }
        return false;
    }
    function buildNavHTML(nodes, parentPath) {
        var html = '';
        var depth = currentHref ? currentHref.split('/').length - 1 : 0;
        var prefix = depth > 0 ? '../'.repeat(depth) : '';
        var expandedFolders = getExpandedFolders();
        for (var i = 0; i < nodes.length; i++) {
            var node = nodes[i];
            if (node.children) {
                var folderId = 'navf-' + (parentPath ? parentPath + '-' : '') + node.name;
                var isOpen = expandedFolders.indexOf(folderId) >= 0 || holdsCurrent(node);
                var folderLabel = escHtml(node.name);
                var iconClass = isOpen ? 'icon open' : 'icon';
                html += '<div class="nav-folder">';
                if (node.indexHref) {
                    var folderLink = '<a href="' + prefix + node.indexHref + '" onclick="event.stopPropagation()">' + folderLabel + '</a>';
                    html += '<div class="nav-folder-header" onclick="toggleNavFolder(this)">';
                    html += '<span class="' + iconClass + '">' + CHEVRON + '</span>' + folderLink;
                    html += '</div>';
                } else {
                    html += '<div class="nav-folder-header" onclick="toggleNavFolder(this)">';
                    html += '<span class="' + iconClass + '">' + CHEVRON + '</span>' + folderLabel;
                    html += '</div>';
                }
                html += '<div class="nav-folder-children' + (isOpen ? ' open' : '') + '" id="' + folderId + '">';
                if (isOpen) html += buildNavHTML(node.children, folderId);
                else deferredFolders.set(folderId, node.children);
                html += '</div></div>';
            } else {
                var href = prefix + node.href;
                var isActive = currentHref && currentHref === node.href;
                var cls = isActive ? 'nav-page active' : 'nav-page';
                html += '<div class="' + cls + '"><a href="' + href + '">' + escHtml(node.name) + '</a></div>';
            }
        }
        return html;
    }
    function getExpandedFolders() {
        try { return JSON.parse(sessionStorage.getItem('nebula-nav-open') || '[]'); } catch(e) { return []; }
    }
    function saveExpandedFolders(folders) {
        try { sessionStorage.setItem('nebula-nav-open', JSON.stringify(folders)); } catch(e) {}
    }
    var navEl = document.getElementById('nav-tree');
    if (navEl) {
        navEl.innerHTML = buildNavHTML(window.navTree || [], '');
        // Keep the current page visible in a long, deeply nested tree.
        var active = navEl.querySelector('.nav-page.active');
        if (active) {
            var rail = document.querySelector('.sidebar-nav');
            if (rail && active.offsetTop > rail.clientHeight - 120) rail.scrollTop = active.offsetTop - rail.clientHeight / 2;
        }
    }
})();
// ---- Theme toggle ----
(function() {
    var html = document.documentElement;
    var toggle = document.getElementById('theme-toggle');
    // Apply saved preference or default to dark
    var saved = localStorage.getItem('nebula-theme');
    if (saved) { html.setAttribute('data-theme', saved); }
    else { html.setAttribute('data-theme', 'dark'); }
    updateIcon();
    toggle.addEventListener('click', function() {
        var current = html.getAttribute('data-theme');
        var next = current === 'dark' ? 'light' : 'dark';
        html.setAttribute('data-theme', next);
        localStorage.setItem('nebula-theme', next);
        updateIcon();
    });
    function updateIcon() {
        var isDark = html.getAttribute('data-theme') === 'dark';
        // Inline SVG icons that use currentColor (matches text color)
        if (isDark) {
            toggle.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>';
            toggle.title = 'Switch to light mode';
        } else {
            toggle.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/></svg>';
            toggle.title = 'Switch to dark mode';
        }
    }
})();
// ---- D3 graph: load async and draw ----
(function() {
    var _cur = window.pageGraphData && window.pageGraphData.currentHref ? window.pageGraphData.currentHref : "";
    var _dp = _cur.split('/').length - 1;
    var _d3p = _dp > 0 ? '../'.repeat(_dp) + 'graph/d3.min.js' : 'graph/d3.min.js';
    const s = document.createElement("script");
    s.src = _d3p;
    s.onload = () => drawLocalGraph(document.getElementById('local-graph'),window.pageGraphData);
    if (!window.IntersectionObserver) return document.head.appendChild(s);
    const observer = new IntersectionObserver(entries => {
        if (entries.some(entry => entry.isIntersecting)) {
            observer.disconnect();
            document.head.appendChild(s);
        }
    }, {rootMargin:'200px'});
    observer.observe(document.getElementById('local-graph'));
})();
// ---- Search modal ----
(function() {
    var overlay = document.getElementById('search-overlay');
    var input = document.getElementById('search-input');
    var results = document.getElementById('search-results');
    var openBtn = document.getElementById('open-search');
    var closeBtn = document.getElementById('close-search');
    const frame = document.getElementById('graph-iframe');
    const count = document.getElementById('result-count');
    const page = window.pageGraphData;
    const prefix = '../'.repeat(page.currentHref.split('/').length-1);
    const root = new URL(prefix || './',location.href);
    let searchIndex, loading, paths = [], matched = null;

    function syncGraph() {
        frame.contentWindow?.highlightSearch?.(matched,paths[selected]);
    }
    frame.addEventListener('graphready',syncGraph);
    frame.addEventListener('load',() => {
        frame.contentDocument?.addEventListener('keydown',e => {
            if (e.key === 'Escape') closeSearch();
            if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
                e.preventDefault();
                input.focus();
                input.select();
            }
        });
    });

    function escHtml(s) { return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;'); }

    function highlight(text, term) {
        if (!term) return escHtml(text.slice(0,180));
        var idx = text.toLowerCase().indexOf(term.toLowerCase());
        if (idx < 0) return escHtml(text.slice(0, 200));
        var start = Math.max(0, idx - 60);
        var end = Math.min(text.length, idx + term.length + 120);
        var snippet = (start > 0 ? '...' : '') + text.slice(start, end) + (end < text.length ? '...' : '');
        var re = new RegExp(escHtml(term).replace(/[-\\^$*+?.()|[\]{}]/g, '\\$&'), 'gi');
        return escHtml(snippet).replace(re, function(m) { return '<mark>' + m + '</mark>'; });
    }

    // Index of the keyboard-highlighted result, or -1 when nothing is selected.
    var selected = -1;

    function paintSelection() {
        var rows = results.querySelectorAll('.search-result');
        for (var i = 0; i < rows.length; i++) rows[i].classList.toggle('selected', i === selected);
        if (selected >= 0 && rows[selected]) rows[selected].scrollIntoView({ block: 'nearest' });
        syncGraph();
    }

    function move(delta) {
        var rows = results.querySelectorAll('.search-result');
        if (!rows.length) return;
        selected = selected < 0 ? (delta > 0 ? 0 : rows.length-1) : (selected + delta + rows.length) % rows.length;
        paintSelection();
    }

    function render(entries,term) {
        paths = entries.map(entry => entry.path);
        results.replaceChildren();
        for (const entry of entries) {
            const row = document.createElement('a');
            row.className = 'search-result';
            row.href = prefix + entry.path;
            const title = document.createElement('div');
            title.className = 'search-result-title';
            title.textContent = entry.title;
            row.append(title);
            if (entry.tags?.length) {
                const tags = document.createElement('div');
                tags.className = 'search-result-tags';
                for (const tag of entry.tags) {
                    const badge = document.createElement('span');
                    badge.className = 'tag';
                    badge.style.setProperty('--tag-color',tagColor(tag));
                    badge.textContent = tag;
                    tags.append(badge);
                }
                row.append(tags);
            }
            if (entry.content) {
                const snippet = document.createElement('div');
                snippet.className = 'search-result-snippet';
                snippet.innerHTML = highlight(entry.content,term);
                row.append(snippet);
            }
            results.append(row);
        }
        results.scrollTop = 0;
        selected = entries.length && matched ? 0 : -1;
        paintSelection();
    }

    async function doSearch(term) {
        if (!term.trim()) {
            matched = null;
            const nearby = page.local.filter(n => !n.stub).map(n => ({
                ...n,path:decodeURI(new URL(n.href,location.href).pathname.slice(root.pathname.length))
            }));
            count.textContent = nearby.length ? 'Near this page' : 'Current page';
            render(nearby.length ? nearby : [{path:page.currentHref,title:document.querySelector('main h1').textContent,tags:page.tags}]);
            return;
        }
        if (!searchIndex) {
            count.textContent = 'Searching…';
            try {
                loading ??= fetch(prefix+'search.json').then(r => r.json()).then(data => data.map(entry => ({
                    ...entry, lowerTitle:entry.title.toLowerCase(),
                    lowerTags:(entry.tags || []).map(t => t.toLowerCase())
                })));
                searchIndex = await loading;
            } catch {
                loading = null;
                if (input.value === term) count.textContent = 'Search unavailable';
                return;
            }
            if (input.value !== term || !isOpen()) return;
        }
        const query = parseSearch(term);
        const matches = [];
        for (const entry of searchIndex) {
            const score = searchScore(entry,query);
            if (score) matches.push({entry,score});
        }
        matches.sort((a,b) => b.score-a.score);
        matched = new Set(matches.map(m => m.entry.path));
        count.textContent = matches.length > 20 ? 'Top 20 of '+matches.length+' matches' :
            matches.length === 1 ? '1 match' : matches.length+' matches';
        render(matches.slice(0,20).map(m => m.entry),query.text);
        if (!matches.length) results.innerHTML = '<div class="search-empty">No results for &ldquo;'+escHtml(term)+'&rdquo;</div>';
    }

    function openSearch() {
        overlay.showModal();
        if (!frame.hasAttribute('src')) frame.src = prefix+'graph/index.html?explore=1&focus='+encodeURIComponent(page.currentHref);
        input.focus();
        input.select();
        doSearch(input.value);
    }

    function closeSearch() { overlay.close(); }
    overlay.addEventListener('close',() => {
        clearTimeout(pendingSearch);
        input.value = '';
        paths = [];
        results.replaceChildren();
        selected = -1;
        matched = null;
        syncGraph();
    });
    function isOpen() { return overlay.open; }

    document.getElementById('open-full-graph').addEventListener('click',openSearch);
    openBtn.addEventListener('click', openSearch);
    var mobileSearchBtn = document.getElementById('mobile-search');
    if (mobileSearchBtn) mobileSearchBtn.addEventListener('click', openSearch);
    let pendingSearch;
    input.addEventListener('input', function() {
        clearTimeout(pendingSearch);
        selected = -1;
        paths = [];
        results.innerHTML = '';
        pendingSearch = setTimeout(() => doSearch(input.value), 120);
    });
    closeBtn.addEventListener('click', closeSearch);
    results.addEventListener('mousemove', function(e) {
        var row = e.target.closest('.search-result');
        if (!row) return;
        var rows = Array.prototype.slice.call(results.querySelectorAll('.search-result'));
        var idx = rows.indexOf(row);
        if (idx >= 0 && idx !== selected) { selected = idx; paintSelection(); }
    });

    overlay.addEventListener('click',e => {
        if (e.target !== overlay) return;
        const rect = overlay.getBoundingClientRect();
        if (e.clientX < rect.left || e.clientX > rect.right || e.clientY < rect.top || e.clientY > rect.bottom) closeSearch();
    });

    document.addEventListener('keydown', function(e) {
        // Cmd/Ctrl+K opens the palette from anywhere on the page.
        if ((e.metaKey || e.ctrlKey) && (e.key === 'k' || e.key === 'K')) {
            e.preventDefault();
            isOpen() ? closeSearch() : openSearch();
            return;
        }
        if (!isOpen()) return;
        if (e.key === 'Escape') { closeSearch(); }
        else if (e.key === 'ArrowDown') { e.preventDefault(); move(1); }
        else if (e.key === 'ArrowUp') { e.preventDefault(); move(-1); }
        else if (e.key === 'Enter' && e.target === input) {
            var rows = results.querySelectorAll('.search-result');
            if (selected >= 0 && rows[selected]) { e.preventDefault(); window.location.href = rows[selected].getAttribute('href'); }
        }
    });
})();
// ---- Table of contents: highlight the section you're reading ----
(function() {
    var items = document.querySelectorAll('.toc-item');
    if (!items.length || !('IntersectionObserver' in window)) return;
    var byId = {};
    var headings = [];
    items.forEach(function(item) {
        var a = item.querySelector('a');
        if (!a) return;
        var id = decodeURIComponent(a.getAttribute('href').slice(1));
        var h = document.getElementById(id);
        if (!h) return;
        byId[id] = item;
        headings.push(h);
    });
    if (!headings.length) return;
    var visible = new Set();
    function paint() {
        // The topmost heading currently on screen wins; when none is visible
        // (mid-section scrolling) keep the last heading scrolled past.
        var active = null;
        for (var i = 0; i < headings.length; i++) {
            if (visible.has(headings[i].id)) { active = headings[i]; break; }
        }
        if (!active) {
            for (var j = 0; j < headings.length; j++) {
                if (headings[j].getBoundingClientRect().top < 120) active = headings[j];
            }
        }
        // At the top of the page nothing has been scrolled past yet — mark the first section.
        if (!active && window.scrollY < 160) active = headings[0];
        items.forEach(function(item) { item.classList.remove('active'); });
        if (active && byId[active.id]) byId[active.id].classList.add('active');
    }
    var obs = new IntersectionObserver(function(entries) {
        entries.forEach(function(en) {
            if (en.isIntersecting) visible.add(en.target.id); else visible.delete(en.target.id);
        });
        paint();
    }, { rootMargin: '-80px 0px -70% 0px' });
    headings.forEach(function(h) { obs.observe(h); });
    window.addEventListener('scroll', paint, { passive: true });
    paint();
})();
// ---- Heading links: hover a heading for a button that copies a link to it ----
(function() {
    var link = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>';
    var check = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg>';
    var toast = null, toastTimer = null;
    function notify(msg) {
        if (!toast) {
            toast = document.createElement('div');
            toast.className = 'heading-link-toast';
            toast.setAttribute('role', 'status');
            document.body.appendChild(toast);
        }
        toast.textContent = msg;
        toast.classList.add('show');
        clearTimeout(toastTimer);
        toastTimer = setTimeout(function() { toast.classList.remove('show'); }, 1600);
    }
    function copy(text) {
        if (navigator.clipboard && window.isSecureContext) return navigator.clipboard.writeText(text);
        return new Promise(function(resolve, reject) {
            var ta = document.createElement('textarea');
            ta.value = text; ta.setAttribute('readonly', ''); ta.style.position = 'fixed'; ta.style.opacity = '0';
            document.body.appendChild(ta); ta.select();
            try { document.execCommand('copy') ? resolve() : reject(); } catch (e) { reject(e); }
            document.body.removeChild(ta);
        });
    }
    document.querySelectorAll('.markdown-body :is(h1, h2, h3, h4, h5, h6)[id]').forEach(function(h) {
        var a = document.createElement('a');
        a.className = 'heading-link';
        // A real href keeps right-click "Copy link" and middle-click working too.
        a.href = '#' + encodeURIComponent(h.id);
        a.setAttribute('aria-label', 'Copy link to section: ' + h.textContent.trim());
        a.title = 'Copy link to section';
        a.innerHTML = link;
        a.addEventListener('click', function(e) {
            e.preventDefault();
            var url = location.origin + location.pathname + location.search + a.getAttribute('href');
            history.replaceState(null, '', a.getAttribute('href'));
            copy(url).then(function() {
                a.classList.add('copied'); a.innerHTML = check; notify('Link copied');
                setTimeout(function() { a.classList.remove('copied'); a.innerHTML = link; }, 1600);
            }, function() { notify('Couldn\'t copy link'); });
        });
        h.appendChild(a);
    });
})();
// ---- Mermaid: render diagram blocks, re-rendering when the theme flips ----
(async function() {
    var blocks = Array.prototype.slice.call(document.querySelectorAll('.markdown-body pre.mermaid'));
    if (!blocks.length) return;
    var mermaid = (await import('https://cdn.jsdelivr.net/npm/mermaid@11.17.2/dist/mermaid.esm.min.mjs')).default;
    var EXPAND = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 3 21 3 21 9"/><polyline points="9 21 3 21 3 15"/><line x1="21" y1="3" x2="14" y2="10"/><line x1="3" y1="21" x2="10" y2="14"/></svg>';
    var CLOSE = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>';
    // Smallest scale a diagram is shrunk to in the page before it scrolls instead.
    var MIN_INLINE_SCALE = 0.75;

    blocks.forEach(function(b) {
        b.dataset.source = b.textContent;
        var frame = document.createElement('div');
        frame.className = 'mermaid-frame';
        b.parentNode.insertBefore(frame, b);
        frame.appendChild(b);
        var btn = document.createElement('button');
        btn.className = 'mermaid-expand';
        btn.type = 'button';
        btn.title = 'Expand diagram';
        btn.setAttribute('aria-label', 'Expand diagram');
        btn.innerHTML = EXPAND;
        btn.addEventListener('click', function() { openOverlay(b); });
        frame.appendChild(btn);
    });

    // Size an svg to its natural (viewBox) size times a scale clamped to [min, max],
    // fitting availW (and availH, when given) where the clamp allows.
    function fit(svg, availW, availH, min, max) {
        var vb = svg.viewBox && svg.viewBox.baseVal;
        if (!vb || !vb.width) return;
        var scale = availW / vb.width;
        if (availH) scale = Math.min(scale, availH / vb.height);
        scale = Math.max(min, Math.min(max, scale));
        svg.removeAttribute('width');
        svg.removeAttribute('height');
        svg.style.maxWidth = 'none';
        svg.style.width = Math.round(vb.width * scale) + 'px';
        svg.style.height = Math.round(vb.height * scale) + 'px';
    }
    function fitInline(b) {
        var svg = b.querySelector('svg');
        if (!svg) return;
        var cs = getComputedStyle(b);
        fit(svg, b.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight), 0, MIN_INLINE_SCALE, 1);
        updateFades(b);
    }
    function updateFades(b) {
        var max = b.scrollWidth - b.clientWidth;
        b.classList.toggle('fade-start', max > 1 && b.scrollLeft > 1);
        b.classList.toggle('fade-end', max > 1 && b.scrollLeft < max - 1);
    }
    blocks.forEach(function(b) { b.addEventListener('scroll', function() { updateFades(b); }, { passive: true }); });
    new ResizeObserver(function() { blocks.forEach(fitInline); }).observe(document.querySelector('.markdown-body'));

    // Full-screen view: fit the viewport, enlarging small diagrams a little and
    // showing big ones at full size with scrolling.
    function openOverlay(b) {
        var src = b.querySelector('svg');
        if (!src) return;
        var opener = document.activeElement;
        var overlay = document.createElement('div');
        overlay.className = 'mermaid-overlay';
        overlay.setAttribute('role', 'dialog');
        overlay.setAttribute('aria-modal', 'true');
        overlay.setAttribute('aria-label', 'Diagram');
        var panel = document.createElement('div');
        panel.className = 'mermaid-overlay-panel';
        var svg = src.cloneNode(true);
        panel.appendChild(svg);
        var close = document.createElement('button');
        close.className = 'mermaid-expand';
        close.type = 'button';
        close.title = 'Close';
        close.setAttribute('aria-label', 'Close diagram');
        close.innerHTML = CLOSE;
        overlay.appendChild(panel);
        overlay.appendChild(close);
        document.body.appendChild(overlay);
        fit(svg, window.innerWidth - 48 - 64, window.innerHeight - 48 - 64, 1, 1.6);
        function dismiss() {
            overlay.remove();
            document.removeEventListener('keydown', onKey);
            if (opener) opener.focus();
        }
        function onKey(e) { if (e.key === 'Escape') dismiss(); }
        close.addEventListener('click', dismiss);
        overlay.addEventListener('click', function(e) { if (e.target === overlay) dismiss(); });
        document.addEventListener('keydown', onKey);
        close.focus();
    }

    // Blend two #rrggbb colours; t=0 gives a, t=1 gives b.
    function mix(a, b, t) {
        var pa = parseInt(a.slice(1), 16), pb = parseInt(b.slice(1), 16);
        var ch = function(shift) {
            var x = (pa >> shift) & 255, y = (pb >> shift) & 255;
            return Math.round(x + (y - x) * t);
        };
        return '#' + ((1 << 24) | (ch(16) << 16) | (ch(8) << 8) | ch(0)).toString(16).slice(1);
    }

    // Theme the diagrams from the site's own tokens so they match light and dark mode.
    function render() {
        var css = getComputedStyle(document.documentElement);
        var token = function(name) { return css.getPropertyValue(name).trim(); };
        var dark = document.documentElement.getAttribute('data-theme') !== 'light';
        var card = token('--card-bg'), elev = token('--bg-elev'), accent = token('--accent');
        var muted = token('--muted'), heading = token('--heading'), stub = token('--stub');
        var nodeFill = mix(card, accent, dark ? 0.14 : 0.07);
        var nodeLine = mix(card, accent, dark ? 0.55 : 0.45);
        var shadow = dark ? 'rgba(0,0,0,0.35)' : 'rgba(15,23,42,0.08)';
        mermaid.initialize({
            startOnLoad: false,
            securityLevel: 'strict',
            theme: 'base',
            flowchart: { curve: 'basis', nodeSpacing: 34, rankSpacing: 44, padding: 14 },
            sequence: { actorMargin: 44, boxMargin: 8, noteMargin: 10, messageMargin: 34, mirrorActors: false },
            themeVariables: {
                darkMode: dark,
                fontFamily: 'Inter, ui-sans-serif, system-ui, sans-serif',
                fontSize: '14px',
                background: elev,
                primaryColor: nodeFill,
                primaryTextColor: heading,
                primaryBorderColor: nodeLine,
                secondaryColor: mix(card, accent, dark ? 0.08 : 0.04),
                tertiaryColor: elev,
                lineColor: mix(elev, muted, 0.8),
                textColor: token('--text'),
                clusterBkg: mix(elev, accent, dark ? 0.04 : 0.025),
                clusterBorder: mix(elev, muted, 0.45),
                edgeLabelBackground: elev,
                actorBkg: nodeFill,
                actorBorder: nodeLine,
                actorTextColor: heading,
                actorLineColor: mix(elev, muted, 0.4),
                signalColor: mix(elev, muted, 0.85),
                signalTextColor: token('--text'),
                labelBoxBkgColor: nodeFill,
                labelBoxBorderColor: nodeLine,
                labelTextColor: heading,
                loopTextColor: muted,
                noteBkgColor: mix(card, stub, dark ? 0.14 : 0.1),
                noteBorderColor: mix(card, stub, 0.45),
                noteTextColor: heading,
                activationBkgColor: mix(card, accent, 0.25),
                activationBorderColor: nodeLine,
                sequenceNumberColor: dark ? token('--bg') : '#ffffff'
            },
            // Softer, rounder shapes than Mermaid's defaults.
            themeCSS: [
                '.node rect, .node polygon, .node circle, .node ellipse, .node path { stroke-width: 1px; }',
                '.node rect, rect.actor, rect.note, rect.labelBox { rx: 9px; ry: 9px; }',
                '.node, rect.actor { filter: drop-shadow(0 1px 2px ' + shadow + '); }',
                '.nodeLabel, .actor tspan { font-weight: 500; }',
                '.cluster rect { rx: 14px; ry: 14px; stroke-dasharray: 5 4; stroke-width: 1px; }',
                '.cluster-label .nodeLabel { font-size: 11px; font-weight: 600; letter-spacing: 0.08em; text-transform: uppercase; color: ' + muted + '; }',
                '.flowchart-link { stroke-width: 1.25px; }',
                '.edgeLabel p, .edgeLabel span { color: ' + muted + '; font-size: 12.5px; }',
                '.labelBkg, .edgeLabel { border-radius: 6px; }',
                '.messageLine0, .messageLine1 { stroke-width: 1.25px; }',
                '.actor-line { stroke-dasharray: 3 4; }',
                '.loopLine { stroke-dasharray: 4 4; stroke-width: 1px; }',
                '.messageText, .loopText, .noteText { font-size: 13px; }',
                'marker[id$="sequencenumber"] circle { fill: ' + accent + '; stroke: none; }',
                '.sequenceNumber { font-size: 11px; font-weight: 600; }'
            ].join('\n')
        });
        blocks.forEach(function(b) { b.removeAttribute('data-processed'); b.textContent = b.dataset.source; });
        return mermaid.run({ nodes: blocks, suppressErrors: true }).then(function() { blocks.forEach(fitInline); });
    }
    render();
    new MutationObserver(render).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
})();

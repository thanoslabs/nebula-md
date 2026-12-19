function tagColor(tag) {
    tag = tag.split('/', 1)[0];
    const custom = typeof tagStyles !== "undefined" && tagStyles.get(tag.toLowerCase());
    if (custom?.color) return custom.color;
    let hash = 0;
    for (const char of tag.toLowerCase()) hash = (Math.imul(hash, 31) + char.codePointAt(0)) >>> 0;
    return 'hsl(' + (hash % 360) + ' 65% 56%)';
}

function decorateNodes(node) {
    node.attr('data-note-node', d => d.stub ? null : '');
    node.style('--tag-color', d => d.color || (d.tags?.length ? tagColor(d.tags[0]) : null));
    node.attr('aria-label',d => [d.title, ...(d.tags || [])].join(' · '));
    node.filter(d => d.symbol).append('text')
        .attr('class', 'symbol').attr('text-anchor', 'middle').attr('dy', '0.35em')
         .style('fill', d => {
            const c = d3.rgb(d.color || (d.tags?.length ? tagColor(d.tags[0]) : '#888'));
            return c.r * .299 + c.g * .587 + c.b * .114 < 130 ? '#fff' : '#111';
        })
        .style('pointer-events', 'none').text(d => d.symbol);
}

function parseSearch(term) {
    const filters = [];
    const text = term.replace(/(^|\s)(tags?|title):(?:"([^"]*)"|(\S+))/gi,
        (_, space, field, phrase, word) => {
            filters.push({field: field.toLowerCase(), value: (phrase ?? word).toLowerCase()});
            return space;
        });
    return {filters, text: filters.length ? text.trim().replace(/\s+/g, ' ') : text};
}

function searchScore(entry, query) {
    const title = entry.lowerTitle ?? entry.title.toLowerCase();
    const tags = entry.lowerTags ?? (entry.tags || []).map(tag => tag.toLowerCase());
    for (const {field, value} of query.filters) {
        if (!value || !(field === 'title' ? title.includes(value) : tags.includes(value))) return 0;
    }
    const q = query.text.toLowerCase();
    if (!q) return query.filters.length ? 1 : 0;
    return (title.includes(q) ? 10 : 0) + ((entry.lowerContent ??= entry.content.toLowerCase()).includes(q) ? 1 : 0)
        + tags.filter(tag => tag.includes(q)).length * 5;
}
